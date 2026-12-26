# Source record: Google Cloud, best practices for Terraform

A copy of the ten pages of Google Cloud's *Best practices for using Terraform*, turned into Markdown, so that work in this repo can read them without the network ([#80](https://github.com/ae-lexs/ai-software-factory/issues/80)). The Terraform skill, [`skills/terraform/SKILL.md`](../../skills/terraform/SKILL.md), cites them by page and heading.

| | |
|---|---|
| Publisher | Google LLC, [Google Cloud documentation](https://docs.cloud.google.com/docs/terraform/best-practices/general-style-structure) |
| Retrieved | 2026-12-25, from `https://docs.cloud.google.com/docs/terraform/best-practices/<page>?hl=en` (`https://cloud.google.com/docs/terraform/best-practices-for-terraform` redirects to the first page) |
| Pages' dates | "Last updated 2026-12-10 UTC" on nine pages; `dependency-management` says 2026-12-17 |
| Licence | Each page: "Except as otherwise noted, the content of this page is licensed under the [Creative Commons Attribution 4.0 License](https://creativecommons.org/licenses/by/4.0/), and code samples are licensed under the [Apache 2.0 License](https://www.apache.org/licenses/LICENSE-2.0)." |

**Attribution (CC BY 4.0, section 3(a)).** The text is Google's, from the pages named below, under the licence above. It is provided as is, with no warranty: see the licence's section 5. The rest of this repo is under the [Apache License 2.0](../../LICENSE).

**What changed (section 3(a)(1)(B)).** The copy is not byte for byte: each page was cut to its title and article body, and turned from HTML into Markdown. No sentence was edited. The cut drops the site's navigation, the page's feedback widgets and footer, and the attributes of the site's own `devsite-*` elements. The conversion keeps the text, the headings, the lists and the code samples, and leaves a few of the site's HTML elements as they were (empty `<div>`s, `<span class="compare-better">` labels, links with `class="external"`). Links to other Google Cloud pages stay relative, as on the site (`/docs/...` is `https://docs.cloud.google.com/docs/...`), so they don't resolve here.

## Files

| File | Page | Its date |
|---|---|---|
| `general-style-structure.md` | Best practices for general style and structure | 2026-12-10 |
| `reusable-modules.md` | Best practices for reusable modules | 2026-12-10 |
| `root-modules.md` | Best practices for root modules | 2026-12-10 |
| `dependency-management.md` | Best practices on dependency management | 2026-12-17 |
| `cross-config-communication.md` | Best practices for cross-configuration communication | 2026-12-10 |
| `working-with-resources.md` | Best practices when working with Google Cloud resources | 2026-12-10 |
| `version-control.md` | Best practices for version control | 2026-12-10 |
| `operations.md` | Best practices for Terraform operations | 2026-12-10 |
| `security.md` | Best practices for security | 2026-12-10 |
| `testing.md` | Best practices for testing | 2026-12-10 |

sha256 sums of the files here, as committed:

```
9774441c8ef87e08d26fc7d6970635775bc81fb209cbb506214622d757b33ad6  cross-config-communication.md
2dc4f0a0bc5a6b1608096737f07128599c43961e3d2ce06fe9be656eec4627b0  dependency-management.md
64e5dd81b8c3a34307ca5d32c5b3927bd94be0f9d8796e51d52dc336925d6558  general-style-structure.md
fb7ad555e49642dd95af9473feb2aac69f51881d8af9ddfbe4139bff6d2bbef0  operations.md
39fe9900a98989e02cd68996ad36818068a835691ac0b9adbef1a911915639be  reusable-modules.md
4db101977f539702134bf32566131074f6555b4ad5f1c680476addeeb22aa7ea  root-modules.md
71c8e6cf9792de485e9771baa564c40afd27ae37820a4417acc36ecfb0cba242  security.md
4b764b79b2accd3529d5fdd9ee8c391e88c8c8e2b15b4ca0edcebacfa5054488  testing.md
58f2c00cdbdfedb1c17c6aa6cc60ecd96faad5ef02806dfe50b1869a972e88d9  version-control.md
4747b6cafb153f5855555c91595033030a937cb0ce566dfa0717c8a79b56b021  working-with-resources.md
```

[`pages_test.go`](pages_test.go) holds the same sums. It fails when a page's bytes change, a page is missing, or a file with no sum is added. It runs with `go test ./...`, so in `make go` and CI's `go` job.

The sums are of this copy, not of the site: the HTML Google serves changes from one request to the next (scripts, build stamps), so no sum of it would hold. What pins the text is the retrieval date, the pages' own dates and the method below.

## How the copy was made

Each page was saved with `curl -sSL`, cut by the script below (in `python:3.12-alpine`, `python@sha256:c5ba3deef00c7758561a0f03c26f44f10589263d40e732b8748e0d1f38f6dd89`), then converted with `pandoc -f html -t gfm --wrap=none` (pandoc 3.6.4, `pandoc/core@sha256:5b8a29d9b70d5d8ca766e5d1dcfc41916b23ab79276a80527be70516110f4c1e`).

```python
# Cut a docs.cloud.google.com page down to its title and article body.
import sys, re
src, dst = sys.argv[1], sys.argv[2]
s = open(src, encoding="utf-8").read()
t = s.find('<h1 class="devsite-page-title"')
title = re.sub(r"\s+", " ", re.sub(r"<span.*", "", s[t:s.find("</h1>", t)], flags=re.S).split(">", 1)[1]).strip()
b = s.find('<div class="devsite-article-body')
b = s.find(">", b) + 1
e = s.find("<devsite-hats-survey", b)
if e < 0:
    e = s.find("<devsite-thumb-rating", b)
body = s[b:e]
body = re.sub(r"<devsite-(?:code|selector|tabs?|expandable|feature-tooltip)[^>]*>|</devsite-[a-z-]+>", "", body)
open(dst, "w", encoding="utf-8").write("<h1>%s</h1>\n%s" % (title, body))
```

## Moving the pin

Don't edit a page here. Fetch all ten again with the method above, on one day. In one pull request, replace the pages, the sums in `pages_test.go` and in this file, the retrieval date and the pages' dates here, and the `retrieved` pin in the skill and in its citation test (`internal/skillcheck`). A page Google added or removed is a change to the table above and to the test's list. If a page's licence line changed, stop: the copy rests on it.
