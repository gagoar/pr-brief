# Mermaid click test

```mermaid
graph LR
  A["A: href to file on branch"]
  B["B: href to example.com, _blank"]
  C["C: click callback"]
  D["D: plain box"]
  A --> B --> C --> D
  click A href "https://github.com/gagoar/pr-brief/blob/scratch/mermaid-click-test/click-test.md" "tooltip A"
  click B href "https://example.com" _blank
  click C callback "tooltip C"
```
