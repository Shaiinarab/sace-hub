// Search runs two ways. With a Go server (cmd/serve) htmx swaps in results from
// /api/search. On GitHub Pages that route does not exist, so the first failed
// request permanently downgrades to filtering the cards already on the page.
// htmx 4.0.2 event names: htmx:before:request / htmx:after:request, with
// failures reported as htmx:error and htmx:response:error (the 3.x names
// htmx:beforeRequest etc. no longer exist).
const form = document.querySelector<HTMLFormElement>("form[hx-get]");
const input = document.querySelector<HTMLInputElement>("#path-search");
const results = document.querySelector<HTMLElement>("#path-results");

let serverSearch = Boolean(form && results);
const activeFilter: Record<string, string> = { band: "all", cat: "all" };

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
    const textMatches = needle === "" || (card.textContent ?? "").toLocaleLowerCase().includes(needle);
    const bandOk = activeFilter.band === "all" || card.dataset.band === activeFilter.band;
    const catOk = activeFilter.cat === "all" || card.dataset.cat === activeFilter.cat;
    const matches = textMatches && bandOk && catOk;
    card.hidden = !matches;
    if (matches) visible += 1;
  }
  const empty = emptyState();
  if (empty) empty.hidden = visible !== 0 || (needle === "" && activeFilter.band === "all" && activeFilter.cat === "all");
}

function fallBack(reason: string): void {
  if (!serverSearch) return;
  serverSearch = false;
  console.info(`[sace] /api/search unavailable (${reason}); filtering on the client.`);
  filterLocally(input?.value ?? "");
}

if (form) {
  form.addEventListener("htmx:before:request", (event) => {
    if (!serverSearch) event.preventDefault();
  });
  form.addEventListener("submit", (event) => {
    if (serverSearch) return;
    event.preventDefault();
    filterLocally(input?.value ?? "");
  });
  document.body.addEventListener("htmx:after:request", (event) => {
    const detail = (event as CustomEvent<{ failed?: boolean }>).detail;
    if (detail?.failed) fallBack("htmx:after:request");
  });
  for (const name of ["htmx:error", "htmx:response:error"]) {
    document.body.addEventListener(name, () => fallBack(name));
  }
}

input?.addEventListener("input", () => {
  if (!serverSearch) filterLocally(input.value);
});

// Level / category chips filter the cards in place on every host (static Pages
// included), independent of the text search path above.
for (const chip of document.querySelectorAll<HTMLButtonElement>(".chip[data-filter-group]")) {
  chip.addEventListener("click", () => {
    const group = chip.dataset.filterGroup;
    const value = chip.dataset.filterValue;
    if (!group || !value) return;
    activeFilter[group] = value;
    for (const sibling of document.querySelectorAll<HTMLButtonElement>(`.chip[data-filter-group="${group}"]`)) {
      sibling.setAttribute("aria-pressed", String(sibling === chip));
    }
    filterLocally(input?.value ?? "");
  });
}
