package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gloathub/glojure/pkg/glj"
	"github.com/gloathub/glojure/pkg/lang"
	_ "GO-MODULE/pkg/handlers/core"
	_ "github.com/gloathub/gloat/ys/pkg/all"
)

var (
	handleHealthFn     lang.IFn
	handleListItemsFn  lang.IFn
	handleGetItemFn    lang.IFn
	handleAddItemFn    lang.IFn
	handleToggleItemFn lang.IFn
	handleDeleteItemFn lang.IFn
)

var (
	kwMethod = lang.NewKeyword("method")
	kwPath   = lang.NewKeyword("path")
	kwBody   = lang.NewKeyword("body")
	kwID     = lang.NewKeyword("id")
	kwStatus = lang.NewKeyword("status")
)

func buildRequest(c *fiber.Ctx, params map[string]string) interface{} {
	pairs := []any{
		kwMethod, c.Method(),
		kwPath, c.Path(),
		kwBody, string(c.Body()),
	}
	for k, v := range params {
		pairs = append(pairs, lang.NewKeyword(k), v)
	}
	return lang.NewMap(pairs...)
}

func sendResponse(c *fiber.Ctx, result interface{}) error {
	if result == nil {
		return c.Status(500).SendString("Handler returned nil")
	}
	resultMap := result.(lang.IPersistentMap)
	status := resultMap.ValAt(kwStatus)
	body := resultMap.ValAt(kwBody)

	statusInt := 200
	if s, ok := status.(int64); ok {
		statusInt = int(s)
	}

	c.Set("Content-Type", "application/json")
	return c.Status(statusInt).SendString(fmt.Sprintf("%v", body))
}

func wrapHandler(fn lang.IFn) fiber.Handler {
	return func(c *fiber.Ctx) error {
		req := buildRequest(c, nil)
		result := fn.Invoke(req)
		return sendResponse(c, result)
	}
}

func wrapHandlerWithParam(fn lang.IFn, paramName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		params := map[string]string{paramName: c.Params(paramName)}
		req := buildRequest(c, params)
		result := fn.Invoke(req)
		return sendResponse(c, result)
	}
}

func main() {
	require := glj.Var("clojure.core", "require")
	require.Invoke(lang.NewSymbol("ys.std"))
	require.Invoke(lang.NewSymbol("ys.dwim"))
	require.Invoke(lang.NewSymbol("ys.v0"))
	require.Invoke(lang.NewSymbol("ys.json"))
	require.Invoke(lang.NewSymbol("handlers.core"))

	handleHealthFn = glj.Var("handlers.core", "handle-health")
	handleListItemsFn = glj.Var("handlers.core", "handle-list-items")
	handleGetItemFn = glj.Var("handlers.core", "handle-get-item")
	handleAddItemFn = glj.Var("handlers.core", "handle-add-item")
	handleToggleItemFn = glj.Var("handlers.core", "handle-toggle-item")
	handleDeleteItemFn = glj.Var("handlers.core", "handle-delete-item")

	app := fiber.New(fiber.Config{
		AppName: "Gloat Fiber Demo",
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Type("html").SendString(indexHTML)
	})

	app.Get("/health", wrapHandler(handleHealthFn))
	app.Get("/api/items", wrapHandler(handleListItemsFn))
	app.Get("/api/items/:id", wrapHandlerWithParam(handleGetItemFn, "id"))
	app.Post("/api/items", wrapHandler(handleAddItemFn))
	app.Put("/api/items/:id/toggle", wrapHandlerWithParam(handleToggleItemFn, "id"))
	app.Delete("/api/items/:id", wrapHandlerWithParam(handleDeleteItemFn, "id"))

	fmt.Println("Gloat Fiber Demo running on http://localhost:3000")
	fmt.Println("Try: curl http://localhost:3000/health")
	log.Fatal(app.Listen(":3000"))
}

const indexHTML = `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>Gloat Fiber Demo</title>
<style>
  body { font-family: system-ui, sans-serif; max-width: 720px; margin: 2em auto; padding: 0 1em; color: #222; }
  h1 { color: #2563eb; }
  pre { background: #f3f4f6; padding: 1em; border-radius: 6px; overflow-x: auto; }
  code { font-size: 0.95em; }
  .endpoint { margin-bottom: 0.5em; }
  .method { font-weight: bold; color: #059669; }
  .method-post { color: #d97706; }
  .method-put { color: #7c3aed; }
  .method-delete { color: #dc2626; }
  button { background: #2563eb; color: white; border: none; padding: 0.4em 1em; border-radius: 4px; cursor: pointer; margin: 0.2em; }
  button:hover { background: #1d4ed8; }
  #output { white-space: pre-wrap; min-height: 2em; }
  .desc { color: #666; font-size: 0.9em; }
</style>
</head>
<body>
<h1>Gloat Fiber Demo</h1>
<p>A todo-list JSON API with handlers written in
<a href="https://clojure.org">Clojure</a>, compiled to a native Go binary
via <a href="https://github.com/gloathub/gloat">Gloat</a>, served by
<a href="https://github.com/gofiber/fiber">Fiber</a>.</p>

<h2>Try it</h2>
<div>
  <button onclick="api('GET','/health')">GET /health</button>
  <button onclick="api('POST','/api/items',{name:'milk'})">POST item "milk"</button>
  <button onclick="api('POST','/api/items',{name:'eggs'})">POST item "eggs"</button>
  <button onclick="api('GET','/api/items')">GET /api/items</button>
  <button onclick="api('GET','/api/items/1')">GET /api/items/1</button>
  <button onclick="api('PUT','/api/items/1/toggle')">PUT toggle 1</button>
  <button onclick="api('DELETE','/api/items/1')">DELETE item 1</button>
</div>
<h3>Response</h3>
<pre><code id="output">Click a button above...</code></pre>

<h2>API Endpoints</h2>
<div class="endpoint"><span class="method">GET</span> <code>/health</code> <span class="desc">Health check</span></div>
<div class="endpoint"><span class="method">GET</span> <code>/api/items</code> <span class="desc">List all items</span></div>
<div class="endpoint"><span class="method">GET</span> <code>/api/items/:id</code> <span class="desc">Get item by ID</span></div>
<div class="endpoint"><span class="method method-post">POST</span> <code>/api/items</code> <span class="desc">Add item (body: {"name":"..."})</span></div>
<div class="endpoint"><span class="method method-put">PUT</span> <code>/api/items/:id/toggle</code> <span class="desc">Toggle done status</span></div>
<div class="endpoint"><span class="method method-delete">DELETE</span> <code>/api/items/:id</code> <span class="desc">Delete item</span></div>

<h2>How it works</h2>
<p>The request handlers are pure Clojure functions that receive a request map
and return a response map. A thin Go shim bridges Fiber's HTTP context to
Clojure via <code>glj.Var().Invoke()</code>. JSON stays inside Clojure
(via <code>ys.json</code>), so Go only reads <code>:status</code> and
<code>:body</code> from the response.</p>

<script>
async function api(method, path, body) {
  const out = document.getElementById('output');
  const opts = {method};
  if (body) opts.body = JSON.stringify(body);
  try {
    const r = await fetch(path, opts);
    const text = await r.text();
    let display = method + ' ' + path + '\n' + r.status + '\n';
    try { display += JSON.stringify(JSON.parse(text), null, 2); }
    catch { display += text; }
    out.textContent = display;
  } catch(e) { out.textContent = 'Error: ' + e.message; }
}
</script>
</body>
</html>`
