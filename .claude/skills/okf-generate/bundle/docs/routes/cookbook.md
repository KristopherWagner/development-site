---
type: Route
title: Cookbook
description: A collection of recipes and culinary content.
tags: [content, cookbook]
resource: src/routes/cookbook.tsx
generated: { by: human:kristopher, at: "2026-11-30T14:30:00Z" }
verified: { by: human:kristopher, at: "2026-11-30T14:30:00Z" }
---

# Cookbook Route

This route handles the display of recipes and culinary content.

## Features

- List view of recipes.
- Detailed view for individual recipes.
- Data sourced from `recipes.json`.

## Schema

Individual recipes within this route follow the structure defined in `recipes.json`:

| Field | Type | Description |
|-------|------|-------------|
| url | String | Unique identifier/slug for the recipe |
| description | String | A brief summary of the dish |
| title | String | The display name of the recipe |
| servings | String | The number of people the recipe serves |
| time | String | Estimated preparation/cooking time |
| ingredients | Object[] | List of ingredient objects with quantity, unit, and ingredient fields |
| instructions | String[] | Step-by-step preparation instructions |

## Examples

Example of a recipe entry:

```json
{
  "url": "walnut-pasta",
  "title": "Walnut Pasta",
  "servings": "2 servings",
  "time": "15 minutes",
  "ingredients": [
    { "quantity": 1, "unit": "tablespoon", "ingredient": "olive oil" },
    { "quantity": "1/2", "unit": "cup", "ingredient": "walnut pieces" }
  ],
  "instructions": [
    "In a nonstick skillet over medium-low heat, heat the oil.",
    "Add the nuts and cook, stirring frequently, for 3 to 4 minutes."
  ]
}
```

[^cookbook-route]: Route handles recipe content display
[^recipes-json]: Recipe data source file

[^cookbook-route]: Cookbook route handles culinary content
[^recipes-json]: Recipes.json structure defines recipe schema
