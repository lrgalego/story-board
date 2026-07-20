# htmx & server-state patterns

All interactivity is server round-trips. Handlers own state (query params, form values, in-memory stores) and respond with fragments; htmx swaps only what changed. Reference implementations: `internal/server/demos.go` + `internal/ui/demos/*.templ`.

## Fragment vs full page

`internal/server/render.go`:

- htmx request (`isHX(r)`, i.e. `HX-Request` header) → render a bare fragment via `renderFragments(w, r, comps...)` (plus an OOB sidebar re-render in the storybook).
- Direct navigation / deep link → render the full document (`layout.Base` → shell → page).
- Always set `Vary: HX-Request` (renderFragments/renderPage do this).

Handlers backing swappable components follow this shape (see `handleTableDemo`, `handleTabsDemo`, `handleAccordionDemo`):

```go
func (s *Server) handleTableDemo(w http.ResponseWriter, r *http.Request) {
    state := tableState(r)               // all state from query params
    if isHX(r) {
        renderFragments(w, r, demos.TableDemoFragment(state))
        return
    }
    s.renderPage(w, r, "table", "Table", demos.TableDemo(state)) // deep link
}
```

Use `hx-push-url` on the component (Tabs/Pagination/SortableHead support it via props) to make state deep-linkable.

## Global overlay slots

`layout.Base` mounts three fixed slots once per document (`internal/ui/layout/base.templ`):

| Slot | Used by | Close endpoint |
|---|---|---|
| `#toast-region` (aria-live) | Toast (OOB `afterbegin`) | `GET /toasts/dismiss` (empty response) |
| `#modal-root` | Dialog, ImageLightbox | `GET /modal/close` (empty response) |
| `#panel-root` | SidePanel | `GET /panel/close` (empty response) |

- **Open** an overlay = any element with `hx-get="/your/endpoint" hx-target="#modal-root"` (or `#panel-root`); the handler responds with the Dialog/SidePanel/Lightbox component.
- **Close** = swap the slot empty. The components wire Esc/overlay-click/X themselves via the `/modal/close` / `/panel/close` routes.
- To close a modal **from a handler** (e.g. after a successful form submit inside a dialog), render an OOB empty `#modal-root` alongside your other fragments — see `demos.CloseModalOOB()` used by `handleDialogSubmit`.

## OOB form validation (the `form` catalog demo)

The canonical pattern (`handleFormSubmit` in `internal/server/demos.go`, UI in `internal/ui/demos/form.templ`):

1. The `<form>` posts with `hx-post="..." hx-swap="none"` — no main target.
2. Each form row is a `components.Field` with a **stable `ID`**.
3. The handler validates, then re-renders **every** field with `OOB: true`: invalid fields gain `Error`, valid ones keep their submitted `Value` (and drop stale errors).
4. On success, re-render the fields empty + append an OOB success Toast:

```go
renderFragments(w, r,
    demos.SignupNameField(empty, none, true),   // Field with OOB: true
    demos.SignupEmailField(empty, none, true),
    components.Toast(components.ToastProps{
        Variant: components.ToastSuccess, Title: "Account created", OOB: true,
    }),
)
```

An OOB Toast can be appended to **any** handler response, whatever the main swap target is.

## Server-state navigation components

Tabs, TabPanel, Accordion, Pagination, SortableHead never track state client-side. Each interaction is an `hx-get` with the state in query params (`?tab=`, `?open=`, `?page=`, `?sort=&dir=`); the handler recomputes and re-renders the whole container with `hx-swap="outerHTML"`. Give the container a stable `ID` (it's the hx-target).

## Loading affordance

`.htmx-request` (in `base.css`) dims and disables the in-flight element automatically — no spinners needed for quick round trips.

## Sanitization

Any user-supplied HTML (Editor content) must pass through `internal/sanitize` (`sanitize.HTML`, `sanitize.Text`) before storage/rendering. See `handleEditableSave`.
