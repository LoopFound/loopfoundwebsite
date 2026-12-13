# goweb: Go static build of loopfound.in (experimental)

Lives on the `go-migration` branch only. The live site on `main` is untouched.

Go (`html/template`) renders every route to plain HTML at build time. No React
runtime ships to the browser, only `site.css` and a tiny `site.js` for the
mobile menu. Tailwind still compiles the CSS, reusing `src/index.css` and
`tailwind.config.ts` so the design matches.

## Run

```sh
npm run build:go               # writes ../dist-go
cd goweb && go run . -serve -out ../dist-go   # rebuild HTML + serve on :8080 (run build:go once first for site.css)
```

## Files

- `data.go`: services and projects (ported from `src/data/seoPages.ts`)
- `main.go`: routes, JSON-LD schema, sitemap, file copying, dev server
- `templates/layout.html`: head/SEO tags, nav, footer
- `templates/pages.html`: page bodies
- `static/site.js`: progressive enhancement only

## Ported so far

`/services`, `/services/*` (5), `/projects`, `/projects/*` (4), `404.html`, `sitemap.xml` (these routes only), `public/` assets.

## Still to port

- Pages: `/`, `/about`, `/contact`, `/referral`, `/sitemap`, `/privacy`, `/terms`, team member pages
- Organization + WebSite schema on every page (needs `src/data/team.ts`)
- Contact form (post to Formspree directly or keep `api/contact.ts`)
- Analytics consent banner (Clarity, GTM), Vercel Analytics
- Animations (GSAP/framer-motion) as small vanilla JS or CSS
- Vercel config switch (`outputDirectory: dist-go`) only when parity is reached
- Lighthouse + rankings comparison against the React build before switching
