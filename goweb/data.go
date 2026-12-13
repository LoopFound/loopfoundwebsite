package main

// Content ported from src/data/seoPages.ts. Keep both in sync until the React site is retired.

const siteURL = "https://www.loopfound.in"
const ogImage = siteURL + "/images/loopfound-logo.jpg"
const organizationID = siteURL + "/#organization"
const websiteID = siteURL + "/#website"
const servicesLastUpdated = "2026-11-14"

type FAQ struct{ Q, A string }

type Service struct {
	Slug, Name, Title, Description, Headline, Intro, Answer, Audience string
	Points                                                            []string
	FAQs                                                              []FAQ
}

type Step struct{ Step, Text string }

type Project struct {
	Slug, Name, Type, Title, Description, Summary, LiveURL, Client, Challenge, Stack, Image string
	Services, Delivered                                                                     []string
}

const priceAnswer = "Every project is priced on its requirements. We start with a short meeting to understand your goals, pages and features, then share a clear scope and a fixed quote before any work begins. There is no charge for this first conversation."

var services = []Service{
	{
		Slug: "web-design", Name: "Web Design",
		Title:       "Web Design Company in Chennai | Loop Found",
		Description: "Loop Found designs clear, responsive, conversion-focused websites for growing businesses in Chennai, Tamil Nadu and across India.",
		Headline:    "WEB DESIGN THAT EARNS ATTENTION.",
		Intro:       "We shape useful website structures, clear visual systems, and responsive interfaces for businesses that need a stronger digital presence.",
		Points:      []string{"Website strategy and information architecture", "Responsive interface design", "Conversion-focused page structure", "Accessible design systems"},
		Answer:      "Web design is planning how a website is structured, how it looks, and how visitors move from first impression to enquiry. Loop Found is a Chennai-based web design company that designs responsive business websites, landing pages and design systems for startups, schools, event organisers and growing businesses across India.",
		Audience:    "Businesses launching a first website, brands whose current site does not reflect their quality, and teams that need landing pages built around one clear action.",
		FAQs: []FAQ{
			{"How much does web design cost?", priceAnswer},
			{"What does a web design project include?", "A sitemap and page structure, wireframes for key pages, a visual design system (type, colour, components), responsive layouts for mobile, tablet and desktop, and design files handed to development."},
			{"Do you design for mobile first?", "Yes. Most visitors arrive on phones, so layouts, navigation and calls to action are planned for small screens first and then expanded for larger ones."},
		},
	},
	{
		Slug: "web-development", Name: "Web Development",
		Title:       "Web Development Company in Chennai | Loop Found",
		Description: "Loop Found builds fast, responsive and maintainable websites and web applications for businesses in Chennai and across India.",
		Headline:    "WEB DEVELOPMENT BUILT TO LAST.",
		Intro:       "We turn approved designs and business requirements into reliable websites that work across devices and remain practical to maintain.",
		Points:      []string{"Responsive frontend development", "Custom web application interfaces", "Performance and accessibility", "Deployment and launch support"},
		Answer:      "Web development is turning a design into a working website or web application that loads fast, works on every device, and is easy to update. Loop Found is a Chennai-based web development company building websites and web apps with modern frameworks such as React, TypeScript and Tailwind CSS for businesses across India.",
		Audience:    "Businesses that already have a design or brand, teams replacing a slow or hard-to-edit site, and organisations that need custom features like forms, bookings, portals or integrations.",
		FAQs: []FAQ{
			{"How much does web development cost?", priceAnswer},
			{"Which technologies do you use?", "We typically build with React, TypeScript, Vite and Tailwind CSS, deploy to platforms such as Vercel or Netlify, and connect analytics, CRM, forms and booking tools as the project needs."},
			{"Will my website be fast and SEO-ready?", "Yes. Pages are prerendered or server-rendered so search engines and AI crawlers can read the content, and every launch includes titles, descriptions, canonical tags, a sitemap and structured data."},
		},
	},
	{
		Slug: "ui-ux-design", Name: "UI/UX Design",
		Title:       "UI/UX Design Services in Chennai | Loop Found",
		Description: "Loop Found creates clear UI/UX systems and user journeys for websites and digital products in Chennai, Tamil Nadu.",
		Headline:    "INTERFACES PEOPLE UNDERSTAND.",
		Intro:       "We organize content, actions, and visual hierarchy so customers can understand an offer and move through each experience with confidence.",
		Points:      []string{"User-flow planning", "Wireframes and interface direction", "Responsive interaction design", "Usability and accessibility review"},
		Answer:      "UI/UX design is deciding how people understand and use a digital product: what they see first, what they can do, and how easily they complete a task. Loop Found designs user flows, wireframes and interfaces for websites and web applications for businesses in Chennai and across India.",
		Audience:    "Product teams with a web app or portal, businesses whose visitors drop off before enquiring, and anyone planning a new digital product who needs flows validated before development.",
		FAQs: []FAQ{
			{"How much does UI/UX design cost?", priceAnswer},
			{"What is the difference between UI and UX?", "UX (user experience) is the structure and flow: what steps a user takes and why. UI (user interface) is the visual layer: layout, typography, colour and components. We design both together."},
			{"Do you test designs before development?", "Yes. We review flows and clickable prototypes with you, check accessibility basics like contrast and keyboard use, and adjust before any code is written."},
		},
	},
	{
		Slug: "website-redesign", Name: "Website Redesign",
		Title:       "Website Redesign Services in Chennai | Loop Found",
		Description: "Refresh an outdated business website with clearer messaging, responsive design and modern development from Loop Found in Chennai.",
		Headline:    "A SHARPER WEBSITE FOR WHAT COMES NEXT.",
		Intro:       "We review what your existing website needs to keep, clarify, and improve before rebuilding the experience around current business goals.",
		Points:      []string{"Existing-site review", "Content and navigation restructuring", "Responsive visual redesign", "Performance-focused rebuild"},
		Answer:      "A website redesign rebuilds an existing site so it looks current, explains the business clearly and performs better, while keeping what already works, such as search rankings and useful content. Loop Found redesigns business websites for companies in Chennai and across India.",
		Audience:    "Businesses with an outdated or slow website, sites that are hard to update, and companies whose services or positioning have changed since the site was built.",
		FAQs: []FAQ{
			{"How much does a website redesign cost?", priceAnswer},
			{"Will a redesign hurt my Google rankings?", "It should not if handled carefully. We keep or redirect existing URLs, carry over titles and useful content, and check Search Console after launch so rankings are protected."},
			{"Can you reuse my current content?", "Yes. We audit existing pages, keep what performs, rewrite what is unclear, and remove pages that no longer serve visitors."},
		},
	},
	{
		Slug: "seo-optimization", Name: "SEO Optimization",
		Title:       "Technical SEO Services in Chennai | Loop Found",
		Description: "Improve website crawlability, page structure, performance and search presentation with technical SEO services from Loop Found.",
		Headline:    "HELP SEARCH ENGINES UNDERSTAND YOUR SITE.",
		Intro:       "We improve technical foundations and page structure so search engines can crawl, index, and understand useful website content more reliably.",
		Points:      []string{"Technical SEO review", "Titles, descriptions, canonicals and sitemaps", "Structured data and internal linking", "Search Console launch checks"},
		Answer:      "Technical SEO is making sure search engines can crawl, render, index and understand a website. Loop Found provides technical SEO services in Chennai covering site structure, page metadata, structured data, sitemaps, performance and Search Console setup for business websites across India.",
		Audience:    "New websites preparing for launch, sites that are not appearing in Google, and businesses that want their pages to be clearly understood by both search engines and AI answer engines.",
		FAQs: []FAQ{
			{"How much does technical SEO cost?", priceAnswer},
			{"What does technical SEO include?", "Crawlability and indexing checks, titles and meta descriptions, canonical tags, XML sitemaps, robots.txt, structured data (schema.org), internal linking, Core Web Vitals performance, and Google Search Console setup."},
			{"How long until SEO shows results?", "Technical fixes can be picked up as soon as Google recrawls the pages, but ranking changes usually take weeks to months and depend on competition and content quality."},
		},
	},
}

var serviceProcess = []Step{
	{"Discover", "A short call to understand your business, audience, goals and what the current website is or is not doing."},
	{"Plan", "We agree scope, page structure, deliverables and a fixed quote before any design or development starts."},
	{"Design & build", "We design and develop in reviewable stages so you see progress and can give feedback early."},
	{"Launch & support", "We test across devices, set up analytics and Search Console, launch, and stay available for fixes and updates."},
}

var projects = []Project{
	{
		Slug: "loop-found", Name: "Loop Found", Type: "Studio Website", Image: "/images/projects/project-loopfound-1280.webp",
		Title:       "Loop Found Agency Website | Web Design Case Study",
		Description: "Explore Loop Found's own agency website, combining brand positioning, responsive design, frontend development and referral journeys.",
		Summary:     "Our studio website brings Loop Found's positioning, services, selected work, team, contact flow, and referral program into one responsive experience.",
		Services:    []string{"Brand positioning", "UI/UX design", "Frontend development", "Technical SEO"},
		LiveURL:     "https://www.loopfound.in/",
		Client:      "Loop Found is our own studio: a web design and development company in Chennai, founded in 2025.",
		Challenge:   "We needed a site that explains what we do in seconds, shows real client work, introduces the team, and turns visitors into enquiries, while staying fast and fully readable by search engines and AI assistants.",
		Delivered: []string{
			"An editorial, motion-led homepage with a rotating hero, featured project rail and GSAP scroll animations that respect reduced-motion settings",
			"Dedicated pages for five services, four case studies, the team, contact and a referral program",
			"Prerendered HTML for every route so crawlers and AI agents see the full content without running JavaScript",
			"Structured data for the organization, services, case studies, team and breadcrumbs, plus an XML sitemap, llms.txt and IndexNow",
			"A secure contact form with validation, spam protection and accessible status messages",
			"Consent-based analytics that stay off until a visitor accepts",
		},
		Stack: "React, TypeScript, Vite, Tailwind CSS and GSAP, deployed on Vercel behind Cloudflare.",
	},
	{
		Slug: "haaniya-online-education", Name: "Haaniya Online Education", Type: "Education Platform", Image: "/images/projects/project-haaniya-1280.webp",
		Title:       "Haaniya Online Education Website | Loop Found Project",
		Description: "View Loop Found's website work for Haaniya Online Education, presented as part of the agency's education platform portfolio.",
		Summary:     "An education-focused digital experience presented through clear visual hierarchy and responsive layouts for learners across devices.",
		Services:    []string{"Website design", "Responsive development", "Content hierarchy"},
		LiveURL:     "https://haaniyaonline4u.com/",
		Client:      "Haaniya Online Education (HOE) is an online tutoring provider founded in 2019. It teaches abacus, phonics, mathematics, English and science to students in grades 2 to 8, with small classes for families in India and the UK.",
		Challenge:   "Parents comparing tutoring options need to understand quickly what is taught, for which grades, and how classes work. The website had to present several programmes clearly and stay easy to use on the phones most parents browse on.",
		Delivered: []string{
			"A clear programme structure from early skills (abacus and phonics) through middle-school subjects",
			"Responsive layouts and a pill-style navigation designed for mobile parents",
			"Content hierarchy that answers grade range, subjects and class format up front",
			"Search metadata and social previews for each key page",
			"Analytics loaded only after visitor interaction to keep first load fast",
		},
		Stack: "React and Vite, with a performance-focused build.",
	},
	{
		Slug: "st-brittos-academy", Name: "St. Britto's Academy", Type: "Institutional Website", Image: "/images/projects/project-brittos-1200.webp",
		Title:       "St. Britto's Academy Website | Loop Found Project",
		Description: "View St. Britto's Academy in Loop Found's institutional website portfolio.",
		Summary:     "An institutional website project focused on making academy information and its digital presence easier to discover and navigate.",
		Services:    []string{"Institutional website", "Responsive development", "Information structure"},
		LiveURL:     "https://st-brittos-academy.netlify.app/",
		Client:      "St. Britto's Academy is a CBSE school in Velachery, Chennai, established in 1995, teaching from kindergarten to Class 12.",
		Challenge:   "Families searching for a CBSE school in Velachery need admissions information, academic details and contact options quickly. The school needed a modern website that is easy to navigate and easy for search engines to understand as a local school.",
		Delivered: []string{
			"An institutional website structure organised around academics, facilities and admissions",
			"Responsive design so parents can find information on any device",
			"Local search setup with School and EducationalOrganization structured data, including curriculum, grade range and Velachery location",
			"Titles and descriptions targeting CBSE school searches in Velachery and Chennai",
		},
		Stack: "React and Vite, hosted on Netlify.",
	},
	{
		Slug: "digital-horizon-conclave", Name: "Digital Horizon Conclave", Type: "Event Platform", Image: "/images/projects/project-dhc-1280.webp",
		Title:       "Digital Horizon Conclave Website | Loop Found Project",
		Description: "Explore Loop Found's event platform work for Digital Horizon Conclave 2026.",
		Summary:     "An event-focused website built to present the conclave clearly through an accessible, responsive web experience.",
		Services:    []string{"Event website", "UI/UX design", "Responsive development"},
		LiveURL:     "https://digital-horizon-conclave-2026.vercel.app/",
		Client:      "Digital Horizon Conclave 2026 is an event at Sathyabama Institute of Science and Technology in Chennai, focused on the convergence of AI, gaming and smart realities.",
		Challenge:   "An event site has to explain the theme, schedule and participation details clearly and work smoothly for a large audience of students arriving mostly on mobile.",
		Delivered: []string{
			"An event website presenting the conclave theme and programme",
			"UI/UX design built around the AI, gaming and smart-realities theme",
			"Responsive, accessible layouts for students and visitors on mobile",
		},
		Stack: "Next.js, deployed on Vercel.",
	},
}
