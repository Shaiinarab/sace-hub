// Search runs two ways. With a Go server (cmd/serve) htmx swaps in results from
// /api/search. On GitHub Pages that route does not exist, so the first failed
// request permanently downgrades to filtering the cards already on the page —
// the box keeps working instead of swapping a 404 page into the results grid.
const form = document.querySelector<HTMLFormElement>("form[hx-get]");
const input = document.querySelector<HTMLInputElement>("#path-search");
const results = document.querySelector<HTMLElement>("#path-results");

let serverSearch = Boolean(form && results);

function emptyState(): HTMLElement | null {
  if (!results) return null;
  let node = document.querySelector<HTMLElement>("#path-empty");
  if (!node) {
    node = document.createElement("p");
    node.id = "path-empty";
    node.className = "empty";
    node.textContent = "نتیجه‌ای پیدا نشد. عبارت دیگری را امتحان کنید.";
    results.after(node);
  }
  return node;
}

function filterLocally(query: string): void {
  if (!results) return;
  const needle = query.trim().toLocaleLowerCase();
  let visible = 0;
  for (const card of results.querySelectorAll<HTMLElement>("[data-path-card]")) {
    const matches = needle === "" || (card.textContent ?? "").toLocaleLowerCase().includes(needle);
    card.hidden = !matches;
    if (matches) visible += 1;
  }
  const empty = emptyState();
  if (empty) empty.hidden = visible !== 0 || needle === "";
}

function fallBack(reason: string): void {
  if (!serverSearch) return;
  serverSearch = false;
  console.info(`[sace] /api/search unavailable (${reason}); filtering on the client.`);
  filterLocally(input?.value ?? "");
}

if (form) {
  // Never let the browser navigate to a route the static host cannot serve, and
  // never let htmx swap the host's 404 page into the results grid.
  form.addEventListener("htmx:beforeRequest", (event) => {
    if (!serverSearch) event.preventDefault();
  });
  form.addEventListener("submit", (event) => {
    if (serverSearch) return;
    event.preventDefault();
    filterLocally(input?.value ?? "");
  });
  for (const name of ["htmx:afterRequest", "htmx:sendError", "htmx:swapError", "htmx:timeout"]) {
    document.body.addEventListener(name, (event) => {
      const detail = (event as CustomEvent<{ failed?: boolean }>).detail;
      if (name !== "htmx:afterRequest" || detail?.failed) fallBack(name);
    });
  }
}

input?.addEventListener("input", () => {
  if (!serverSearch) filterLocally(input.value);
});
