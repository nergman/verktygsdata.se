# yo
ARNE

# CSS Naming & Nesting Conventions

Purpose: keep components small, predictable, and themeable using native CSS nesting and shared custom properties.

## Rules
- Component class is the source of layout/shape (required on element): e.g., `.btn`
- Modifier classes use a single underscore prefix and are always applied alongside the component: e.g., `_warning`
- HTML: `class="btn _warning"` (both classes present)
- Author modifiers inside the component with nesting and ampersand to target the same element.

### Example component (CSS)

```css
.btn {
  /* layout / shape / defaults */
  width: 40px;
  height: 40px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-default, #000);
  color: var(--fg-default, #fff);

  /* modifier applied on same element */
  &._warning {
    background: var(--bg-warning);
    color: var(--fg-warning);
  }

  /* state on the same element */
  &.is-disabled { opacity: .6; pointer-events: none; }
}
```

### Theme tokens (CSS)
Define shared tokens in `:root` and prefer variables for colors/spacing:

```css
:root {
  --bg-default: #0b0b0b;
  --fg-default: #fff;
  --bg-warning: #e11;
  --fg-warning: #fff;
}
```

## Guidelines
- Do NOT rely on modifier class alone. If you need a shared utility, use a clear namespace (e.g., `.u-*`) or document that certain modifiers may be used cross-component.
- Nest only for:
  - same-element modifiers/states (`&._modifier`, `&.is-*`)
  - direct child structure (`> .child`)
  - pseudo-classes/elements (`&:hover`, `&::before`)
- Keep nesting shallow (max 1 level for children).
- Accessibility: use semantic state classes (`is-*`) for transient UI state; visual variants (`_*`) for appearance only.

## Enforcement suggestions
- Lint rule (stylelint) or CI check to forbid markup that uses a modifier without its component class.
- Add this file to project docs and include example components.

## Example HTML usage

```html
<button class="btn _warning">!</button>
<button class="btn is-disabled">...</button>
```
