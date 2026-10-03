package root

// htmxConfig is the htmx configuration the page carries. htmx reads only the
// first htmx-config meta, so this one, rendered at the top of the head, keeps
// a meta tag added later (by RootTags, a head hook or injected markup) from
// changing where htmx may send requests.
const htmxConfig = `{"mode":"same-origin"}`
