# GM skill lists

Select **Skill lists…** on Character setup. Add or edit a skill with its name, category (Active, Knowledge or Language), linked attribute and optional group. Active skills require a linked attribute. Knowledge and Language skills always link to Intelligence. **Apply** adds the definition to the reusable list. To add it to a character, use **Browse skills…** and select it in the catalog, choose a rating from 1 to 6, or quick-add it by exact name. **Edit character… → Skills** can still add a one-character skill directly.

Area Knowledge is a one-character type-in. On the Catalog page choose **Area Knowledge…**, then enter the place and rating. Examples: `Greater New Orleans` and `Bourbon Street`. The saved names become `Area Knowledge: Greater New Orleans` and `Area Knowledge: Bourbon Street`, linked to Intelligence. During creation, the quick-add field also accepts `Area Knowledge: <place>` or `AK:<place>`. No Seattle area is preselected. Older character files with `AK:` names remain readable. A GM may still put particular areas in a custom skill list if desired.

The mode menu offers:

| Mode | Catalog behavior |
| --- | --- |
| Bundled skills | Uses the bundled skill entries; keeps the custom list saved but inactive. |
| Bundled + custom | Adds the custom entries and overrides bundled entries with matching names. |
| Custom list only | Shows only the custom skill definitions in skill searches. Equipment and other catalog records remain available. |

Use **Import skill list…** to select a `.json` or `.csv` file. The imported list becomes the active custom list and is copied to the user's RunnerForge configuration. The list and mode load automatically next time. Export the list to another file before importing a different one if it should remain available. **Export JSON…** retains the list name and mode; **Export CSV…** writes skill rows only. Characters already saved keep their skill categories and linked attributes when the GM changes lists.

CSV columns are `name,category,linked_attribute,group`. Copy [`skill-lists/Template.csv`](../skill-lists/Template.csv) to start a list. Categories must be Active, Knowledge or Language; linked attributes are Body, Quickness, Strength, Charisma, Intelligence, Willpower or Reaction. Active rows require that column. Knowledge and Language rows can leave it blank. `group` is optional. The app accepts abbreviations such as `QCK` and `WIL` in imported files.

JSON uses this schema:

```json
{
  "schema": "runnerforge.skill-list.v1",
  "name": "My campaign skills",
  "mode": "replace",
  "skills": [
    {"name": "Data Tracking", "category": "Knowledge", "group": "Investigations"},
    {"name": "Custom combat technique", "category": "Active", "linked_attribute": "Strength", "group": "Combat"}
  ]
}
```

The bundled catalog is not changed by importing a list. The currently selected list lives in the user's configuration directory under `RunnerForge/skill-list.json`. A character save is independent of that file.
