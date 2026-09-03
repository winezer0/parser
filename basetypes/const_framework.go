package basetypes

// Framework value constants used as canonical values for Node.Meta[MetaFramework].
// These identify the web framework or library associated with a node.
const (
	// Go.
	FrameworkGin        = "gin"          // Gin web framework for Go.
	FrameworkEcho       = "echo"         // Echo web framework for Go.
	FrameworkChi        = "chi"          // Chi router for Go.
	FrameworkFiber      = "fiber"        // Fiber web framework for Go.
	FrameworkNetHTTP    = "net/http"     // Go standard library HTTP server.
	FrameworkGorillaMux = "gorilla/mux"  // Gorilla mux router for Go.
	FrameworkGinEchoChi = "gin/echo/chi" // Compound scanner label for Go HTTP routers.

	// JavaScript / TypeScript.
	FrameworkExpress     = "express"       // Express.js web framework for Node.js.
	FrameworkNestJS      = "nestjs"        // NestJS framework for Node.js.
	FrameworkHapi        = "hapi"          // Hapi web framework for Node.js.
	FrameworkFastify     = "fastify"       // Fastify web framework for Node.js.
	FrameworkHono        = "hono"          // Hono web framework for JavaScript/TypeScript.
	FrameworkTRPC        = "trpc"          // tRPC framework for TypeScript.
	FrameworkNextJS      = "nextjs"        // Next.js React framework.
	FrameworkNextJSApp   = "next.js-app"   // Next.js App Router file-based routing.
	FrameworkNextJSPages = "next.js-pages" // Next.js Pages Router file-based routing.
	FrameworkSvelteKit   = "sveltekit"     // SvelteKit file-based routing framework.
	FrameworkRemix       = "remix"         // Remix file-based routing framework.
	FrameworkAxios       = "axios"         // Axios HTTP client for JavaScript.

	// Python.
	FrameworkFastAPI      = "fastapi"       // FastAPI web framework for Python.
	FrameworkDjango       = "django"        // Django web framework for Python.
	FrameworkFlask        = "flask"         // Flask web framework for Python.
	FrameworkFastAPIFlask = "fastapi/flask" // Compound scanner label for Python decorator routers.
	FrameworkCelery       = "celery"        // Celery distributed task queue for Python.
	FrameworkRequests     = "requests"      // Requests HTTP client for Python.

	// Java / Kotlin / Scala.
	FrameworkSpring = "spring" // Spring framework for Java/Kotlin.
	FrameworkKtor   = "ktor"   // Ktor framework for Kotlin.
	FrameworkJAXRS  = "jaxrs"  // JAX-RS REST standard for Java.
	FrameworkPlay   = "play"   // Play framework for Java/Scala.

	// Rust.
	FrameworkAxum    = "axum"    // Axum web framework for Rust.
	FrameworkActix   = "actix"   // Actix web framework for Rust.
	FrameworkReqwest = "reqwest" // Reqwest HTTP client for Rust.

	// C# / .NET.
	FrameworkASPNet = "aspnet" // ASP.NET Core web framework.

	// PHP.
	FrameworkLaravel  = "laravel"  // Laravel web framework for PHP.
	FrameworkSymfony  = "symfony"  // Symfony web framework for PHP.
	FrameworkThinkPHP = "thinkphp" // ThinkPHP web framework for PHP.
	FrameworkDrupal   = "drupal"   // Drupal CMS framework for PHP.

	// Ruby.
	FrameworkRails = "rails" // Ruby on Rails web framework.

	// Protocol.
	FrameworkWebSocket = "websocket" // WebSocket protocol handler.

	// Internal scanner labels.
	FrameworkInlinedWrapper = "inlined-wrapper" // Contract synthesized from inlined wrapper pattern.
)
