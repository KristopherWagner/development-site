---
type: Route
title: Articles
description: A repository of articles and long-form content.
tags: [content, articles]
resource: src/routes/articles.tsx
generated: { by: human:kristopher, at: "2026-11-30T14:30:00Z" }
verified: { by: human:kristopher, at: "2026-11-30T14:30:00Z" }
---

# Articles Route

This route handles the display of articles and related content.

## Features

- List view of articles.
- Detailed view for individual articles.
- Data sourced from `articles.json`.

## Schema

Individual articles within this route follow the structure defined in `articles.json`:

| Field | Type | Description |
|-------|------|-------------|
| href | String | The external URL of the article |
| title | String | The title of the article |

## Examples

Example of an article entry:

```json
{
  "href": "https://www.ynab.com/blog/how-money-can-buy-happiness-wait-what",
  "title": "How Money Can Buy Happiness—Wait, What?"
}
```

[^articles-route]: Route handles articles and long-form content
[^articles-json]: Data source file for article metadata

[^articles-route]: Article route description
[^articles-json]: External links to financial literacy resources
