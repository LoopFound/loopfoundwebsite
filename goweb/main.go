// Command goweb builds the Loop Found site as plain static HTML.
//
//	go run .            build into ../dist-go
//	go run . -serve     build, then serve on http://localhost:8080
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed templates/*.html
var templateFS embed.FS

// Page is everything a template needs to render one route.
type Page struct {
	Path, Title, Description, OGType string
	NoIndex                          bool
	Schemas                          []template.JS
	Body                             string // name of the body template
	Data                             any
	Services                         []Service
	Year                             int
}

func (p Page) Canonical() string { return siteURL + p.Path }

func schema(v any) template.JS {
	b, err := json.Marshal(v)
	if err != nil {
		log.Fatal(err)
	}
	return template.JS(b)
}

type crumb struct{ Name, Path string }

func breadcrumbs(items ...crumb) template.JS {
	list := make([]map[string]any, len(items))
	for i, c := range items {
		list[i] = map[string]any{"@type": "ListItem", "position": i + 1, "name": c.Name, "item": siteURL + c.Path}
	}
	return schema(map[string]any{"@context": "https://schema.org", "@type": "BreadcrumbList", "itemListElement": list})
}

var areaServed = []map[string]string{
	{"@type": "City", "name": "Chennai"},
	{"@type": "AdministrativeArea", "name": "Tamil Nadu"},
	{"@type": "Country", "name": "India"},
}

func pages() []Page {
	out := []Page{
		{Path: "/services", Title: "Web Design & Development Services in Chennai | Loop Found",
			Description: "Explore web design, web development, UI/UX, website redesign and technical SEO services from Loop Found in Chennai, Tamil Nadu.",
			Body:        "services", Schemas: []template.JS{breadcrumbs(crumb{"Home", "/"}, crumb{"Services", "/services"})}},
		{Path: "/projects", Title: "Web Design & Development Portfolio | Loop Found Projects",
			Description: "View selected client projects, institutional websites, education platforms, and custom digital experiences designed and built by Loop Found.",
			Body:        "projects", Schemas: []template.JS{breadcrumbs(crumb{"Home", "/"}, crumb{"Projects", "/projects"})}},
	}
	for _, s := range services {
		path := "/services/" + s.Slug
		out = append(out, Page{
			Path: path, Title: s.Title, Description: s.Description, Body: "service", Data: s,
			Schemas: []template.JS{
				breadcrumbs(crumb{"Home", "/"}, crumb{"Services", "/services"}, crumb{s.Name, path}),
				schema(map[string]any{"@context": "https://schema.org", "@type": "Service", "name": s.Name, "description": s.Description,
					"url": siteURL + path, "areaServed": areaServed, "serviceType": s.Name, "provider": map[string]string{"@id": organizationID}}),
				schema(map[string]any{"@context": "https://schema.org", "@type": "WebPage", "name": s.Title, "url": siteURL + path,
					"dateModified": servicesLastUpdated, "isPartOf": map[string]string{"@id": websiteID},
					"about": map[string]string{"@type": "Service", "name": s.Name}}),
			},
		})
	}
	for _, p := range projects {
		path := "/projects/" + p.Slug
		out = append(out, Page{
			Path: path, Title: p.Title, Description: p.Description, OGType: "article", Body: "project", Data: p,
			Schemas: []template.JS{
				breadcrumbs(crumb{"Home", "/"}, crumb{"Projects", "/projects"}, crumb{p.Name, path}),
				schema(map[string]any{"@context": "https://schema.org", "@type": "CreativeWork", "name": p.Name + " website",
					"description": p.Summary + " " + p.Client, "url": siteURL + path, "genre": p.Type,
					"creator": map[string]string{"@id": organizationID}, "image": siteURL + p.Image,
					"about": strings.Join(p.Services, ", "), "sameAs": p.LiveURL}),
			},
		})
	}
	return out
}

func main() {
	outDir := flag.String("out", "../dist-go", "output directory")
	serve := flag.Bool("serve", false, "serve the output after building")
	addr := flag.String("addr", "localhost:8080", "address for -serve")
	flag.Parse()

	funcs := template.FuncMap{
		"upper": strings.ToUpper,
		"lower": strings.ToLower,
		"pad2":  func(i int) string { return fmt.Sprintf("%02d", i+1) },
		"date":  func(s string) string { t, _ := time.Parse("2006-01-02", s); return t.Format("2 January 2006") },
		"steps": func() []Step { return serviceProcess },
		"plist": func() []Project { return projects },
		"navLinks": func() []struct{ Label, Href string } {
			return []struct{ Label, Href string }{{"OUR WORK", "/projects"}, {"OUR SERVICES", "/services"}, {"OUR CAMPAIGNS", "/referral"}, {"ABOUT US", "/about"}}
		},
	}
	tmpl := template.Must(template.New("").Funcs(funcs).ParseFS(templateFS, "templates/*.html"))

	if err := os.RemoveAll(*outDir); err != nil {
		log.Fatal(err)
	}
	must(copyDir("../public", *outDir))
	must(copyDir("static", *outDir))
	must(copyFiles("../src/assets", filepath.Join(*outDir, "images", "projects"), ".webp"))

	all := pages()
	year := time.Now().Year()
	for _, p := range all {
		p.Services, p.Year = services, year
		target := filepath.Join(*outDir, filepath.FromSlash(strings.TrimPrefix(p.Path, "/")), "index.html")
		must(render(tmpl, p, target))
	}
	must(render(tmpl, Page{Path: "/404", Title: "Page not found | Loop Found", Description: "This page does not exist.",
		NoIndex: true, Body: "notfound", Services: services, Year: year}, filepath.Join(*outDir, "404.html")))
	must(writeSitemap(*outDir, all))
	log.Printf("built %d pages into %s", len(all)+1, *outDir)

	if *serve {
		log.Printf("serving on http://%s", *addr)
		log.Fatal(http.ListenAndServe(*addr, http.FileServer(http.Dir(*outDir))))
	}
}

func render(tmpl *template.Template, p Page, target string) error {
	if p.OGType == "" {
		p.OGType = "website"
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", p); err != nil {
		return fmt.Errorf("%s: %w", p.Path, err)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, buf.Bytes(), 0o644)
}

func writeSitemap(dir string, all []Page) error {
	var b strings.Builder
	lastmod := time.Now().Format("2006-01-02")
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range all {
		fmt.Fprintf(&b, "  <url><loc>%s</loc><lastmod>%s</lastmod></url>\n", p.Canonical(), lastmod)
	}
	b.WriteString("</urlset>\n")
	return os.WriteFile(filepath.Join(dir, "sitemap.xml"), []byte(b.String()), 0o644)
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		return copyFile(path, filepath.Join(dst, rel))
	})
}

func copyFiles(src, dst, ext string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ext) {
			if err := copyFile(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
