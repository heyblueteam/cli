---
title: List Records
description: Query, filter, sort, and paginate records across your organization with the todos query.
icon: List
order: 1
---

For records in multiple databases, see [Database Records](/api/records/database-records) for explicit database scope, supported operations, and field-value formats.

Use the `recordQueries.todos` query to read records from Blue with filtering, sorting, and pagination. Records are `Record` objects in the API; in the app they appear as the cards inside a workspace's lists. A single call can span one organization, several workspaces, or a precise slice defined by assignees, tags, dates, and custom-field conditions.

This query filters records by field values. It is not the search operation: full-text search has its own server-side queries, `searchRecords` and `searchGenericRecords`.

## Request

The query lives under the `recordQueries` namespace. The only required input is `companyIds` — one or more organization IDs or slugs.

```graphql
query ListRecords {
  recordQueries {
    todos(filter: { companyIds: ["company_123"] }) {
      items {
        id
        title
        done
        duedAt
      }
      pageInfo {
        totalItems
        hasNextPage
      }
    }
  }
}
```

The `companyIds`, `projectIds`, and `todoListIds` arrays each accept **IDs or slugs**.

## Parameters

### Arguments

| Argument | Type           | Required | Description                                                                                                      |
| -------- | -------------- | -------- | ---------------------------------------------------------------------------------------------------------------- |
| `filter` | `TodosFilter!` | Yes      | Filter criteria (below). `companyIds` is the only required field.                                                |
| `sort`   | `[TodosSort!]` | No       | Ordering. Defaults to `[]` (the engine's natural order). Multiple keys apply in sequence.                        |
| `limit`  | `Int`          | No       | Items per page. Omit to get **20**. Any value over 500 — and any value `<= 0` — is coerced to **500** (the max). |
| `skip`   | `Int`          | No       | Items to skip for offset pagination. Defaults to `0`. Cannot be combined with `filter.rankBefore`.               |
| `after`  | `String`       | No       | **Removed.** Any value returns a `BAD_USER_INPUT` error — see [Cursor pagination](#cursor-pagination).           |

<Callout variant="warning" title="limit: 0 is not the default">

Omitting `limit` yields 20, but passing `0` (or a negative number) yields 500, not 20. Pass the explicit page size you want.

</Callout>

### TodosFilter

The flat fields below combine with `AND` by default. For mixed AND/OR logic and the full set of conditions (record-name match, completion-date range, last-updated-by actor), use `groups` instead — see [Group filtering](#group-filtering).

| Field                     | Type                       | Description                                                                                                                                                                    |
| ------------------------- | -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `companyIds`              | `[String!]!`               | **Required.** Organization IDs or slugs to query.                                                                                                                              |
| `projectIds`              | `[String!]`                | Restrict to these workspace IDs or slugs.                                                                                                                                      |
| `todoIds`                 | `[String!]`                | Return only these specific records.                                                                                                                                            |
| `assigneeIds`             | `[String!]`                | Records assigned to any of these users.                                                                                                                                        |
| `unassigned`              | `Boolean`                  | When `true`, only records with no assignees.                                                                                                                                   |
| `tagIds`                  | `[String!]`                | Records carrying any of these tags.                                                                                                                                            |
| `tagColors`               | `[String!]`                | Filter by tag color.                                                                                                                                                           |
| `tagTitles`               | `[String!]`                | Filter by tag title.                                                                                                                                                           |
| `todoListIds`             | `[String!]`                | Records in these lists.                                                                                                                                                        |
| `todoListTitles`          | `[String!]`                | Records in lists with these titles.                                                                                                                                            |
| `done`                    | `Boolean`                  | Filter by completion state. Prefer `showCompleted` for the common "hide completed" case.                                                                                       |
| `showCompleted`           | `Boolean`                  | When `false`, completed records are excluded.                                                                                                                                  |
| `startedAt`               | `DateTime`                 | Records with this exact start date.                                                                                                                                            |
| `duedAt`                  | `DateTime`                 | Records with this exact due date.                                                                                                                                              |
| `dueStart`                | `DateTime`                 | Due date on or after this (inclusive).                                                                                                                                         |
| `dueEnd`                  | `DateTime`                 | Due date on or before this (inclusive).                                                                                                                                        |
| `duedAtStart`             | `DateTime`                 | Alias of `dueStart`.                                                                                                                                                           |
| `duedAtEnd`               | `DateTime`                 | Alias of `dueEnd`.                                                                                                                                                             |
| `createdStart`            | `DateTime`                 | Created on or after this.                                                                                                                                                      |
| `createdEnd`              | `DateTime`                 | Created on or before this.                                                                                                                                                     |
| `updatedAt_gt`            | `DateTime`                 | Updated strictly after this.                                                                                                                                                   |
| `updatedAt_gte`           | `DateTime`                 | Updated on or after this.                                                                                                                                                      |
| `search`                  | `String`                   | Match title and text content (case-insensitive).                                                                                                                               |
| `q`                       | `String`                   | Alias of `search`.                                                                                                                                                             |
| `excludeArchivedProjects` | `Boolean`                  | Exclude records in archived workspaces.                                                                                                                                        |
| `archived`                | `Boolean`                  | Archive scope. Omitted/`false` → active records (archived excluded); `true` → only archived records (needs the view-archived permission). See [Archive scope](#archive-scope). |
| `recordName`              | `String`                   | Record-title substring search (`CONTAINS` by default, override with `recordNameOp`).                                                                                           |
| `coordinates`             | `JSON`                     | Polygon coordinates for map-view geo filtering.                                                                                                                                |
| `notAssigneeIds`          | `[String!]`                | Exclude records assigned to any of these users.                                                                                                                                |
| `notTagIds`               | `[String!]`                | Exclude records carrying any of these tags.                                                                                                                                    |
| `notColors`               | `[String!]`                | Exclude records with these tag colors.                                                                                                                                         |
| `notTodoListIds`          | `[String!]`                | Exclude records in these lists.                                                                                                                                                |
| `hasTag`                  | `Boolean`                  | Records that have (or, when `false`, lack) any tag.                                                                                                                            |
| `hasColor`                | `Boolean`                  | Records that have (or lack) a tag color.                                                                                                                                       |
| `hasDueDate`              | `Boolean`                  | Records that have (or lack) a due date.                                                                                                                                        |
| `hasDescription`          | `Boolean`                  | Records that have (or lack) description text.                                                                                                                                  |
| `hasChecklist`            | `Boolean`                  | Records that have (or lack) a checklist.                                                                                                                                       |
| `hasDependency`           | `Boolean`                  | Records that have (or lack) a dependency.                                                                                                                                      |
| `hasReference`            | `Boolean`                  | Records that have (or lack) a reference.                                                                                                                                       |
| `fields`                  | `JSON`                     | Custom-field conditions. See [Custom-field filtering](#custom-field-filtering).                                                                                                |
| `op`                      | `FilterLogicalOperator`    | Logical operator applied across `fields` entries. Defaults to `AND`.                                                                                                           |
| `groups`                  | `[TodoFilterGroupInput!]`  | Nested filter groups. **When provided, every flat field above is ignored** in favor of the groups. See [Group filtering](#group-filtering).                                    |
| `groupLinks`              | `[FilterLogicalOperator!]` | Operators linking adjacent groups; length should be `groups.length - 1`. A shorter list repeats its last operator.                                                             |

### TodosSort

Each value is a `field_DIRECTION` enum member. Pass an array to sort by multiple keys in order.

| Value                                                                  | Sorts by                                                                                                                           |
| ---------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| `rank_ASC` / `rank_DESC`                                               | Manual (drag) order within the list. `rank_DESC` is the default list order — highest rank first, matching the board top to bottom. |
| `title_ASC` / `title_DESC`                                             | Record title, alphabetically.                                                                                                      |
| `createdAt_ASC` / `createdAt_DESC`                                     | Creation date.                                                                                                                     |
| `updatedAt_ASC` / `updatedAt_DESC`                                     | Last-updated date.                                                                                                                 |
| `completedAt_ASC` / `completedAt_DESC`                                 | Completion date.                                                                                                                   |
| `startedAt_ASC` / `startedAt_DESC`                                     | Start date.                                                                                                                        |
| `duedAt_ASC` / `duedAt_DESC`                                           | Due date.                                                                                                                          |
| `createdBy_ASC` / `createdBy_DESC`                                     | Creator.                                                                                                                           |
| `assignees_ASC` / `assignees_DESC`                                     | First name of the record's alphabetically first assignee.                                                                          |
| `todoTags_ASC` / `todoTags_DESC`                                       | The record's alphabetically first tag.                                                                                             |
| `todoListTitle_ASC` / `todoListTitle_DESC`                             | List title.                                                                                                                        |
| `projectName_ASC` / `projectName_DESC`                                 | Workspace name.                                                                                                                    |
| `checklistTitle_ASC` / `checklistTitle_DESC`                           | The record's alphabetically first checklist title.                                                                                 |
| `checklistItemTitle_ASC` / `checklistItemTitle_DESC`                   | The record's alphabetically first checklist-item title.                                                                            |
| `todoCustomFieldDate_ASC` / `todoCustomFieldDate_DESC`                 | Date custom fields, by start date.                                                                                                 |
| `todoCustomFieldSelectSingle_ASC` / `todoCustomFieldSelectSingle_DESC` | Single-select custom fields, by option order.                                                                                      |
| `todoCustomFieldSelectMulti_ASC` / `todoCustomFieldSelectMulti_DESC`   | Multi-select custom fields, by the record's first option in option order.                                                          |
| `todoCustomFieldAssignee_ASC` / `todoCustomFieldAssignee_DESC`         | Assignee custom fields, by the first name that comes first alphabetically.                                                         |
| `todoCustomFieldRollup_ASC` / `todoCustomFieldRollup_DESC`             | Rollup custom fields, by numeric result. Records with no result sort last in ascending order.                                      |
| `todoCustomFieldReferencedBy_ASC` / `todoCustomFieldReferencedBy_DESC` | A REFERENCED_BY custom field, by reference count.                                                                                  |

The custom-field sorts take no field ID. They read every field of that type on each record. If a record has values in more than one such field, the smallest value is its sort key in both directions. For example, a record with two date fields sorts by the earlier date. A record appears once however many values it holds.

### Rank replaces position for manual order

`rank` is the manual-order key for records. The retired `position_ASC` and `position_DESC` values are no longer part of `TodosSort`.

Treat each rank as an opaque string. Compare ranks only between records in the same list. Do not parse a rank, generate one, or compare ranks from different lists. To place or move a record, send `previousId` and/or `nextId`; Blue allocates the new rank.

A rank sort must be the only sort and the filter must resolve to exactly one list. Use `rank_DESC` for the board's top-to-bottom order. For queries that span lists, choose another sort field because each list has its own rank space.

### FilterLogicalOperator

| Value | Meaning                    |
| ----- | -------------------------- |
| `AND` | All conditions must match. |
| `OR`  | Any condition may match.   |

## Response

```json
{
  "data": {
    "recordQueries": {
      "todos": {
        "items": [
          {
            "id": "clm4n8qwx000008l0g4oxdqn7",
            "title": "Draft Q3 launch plan",
            "done": false,
            "duedAt": "2026-07-15T17:00:00.000Z"
          },
          {
            "id": "clm4n8qwx000108l0haz1f2pe",
            "title": "Review pricing page copy",
            "done": true,
            "duedAt": null
          }
        ],
        "pageInfo": {
          "totalItems": 2,
          "hasNextPage": false
        }
      }
    }
  }
}
```

### TodosResult

| Field      | Type         | Description               |
| ---------- | ------------ | ------------------------- |
| `items`    | `[Record!]!` | The records on this page. |
| `pageInfo` | `PageInfo!`  | Pagination metadata.      |

### PageInfo

| Field             | Type       | Description                                                                                              |
| ----------------- | ---------- | -------------------------------------------------------------------------------------------------------- |
| `totalItems`      | `Int`      | Total records matching the filter, across all pages.                                                     |
| `totalPages`      | `Int`      | Total pages at the current `limit`.                                                                      |
| `page`            | `Int`      | Current page, derived from `skip` and `limit`.                                                           |
| `perPage`         | `Int`      | Page size in effect (the resolved `limit`).                                                              |
| `hasNextPage`     | `Boolean!` | Whether a next page exists.                                                                              |
| `hasPreviousPage` | `Boolean!` | Whether a previous page exists.                                                                          |
| `nextCursor`      | `String`   | Deprecated. Always `null` on this query — the keyset cursor it fed was retired with `position` ordering. |
| `startCursor`     | `String`   | Deprecated. See `nextCursor`.                                                                            |
| `endCursor`       | `String`   | Deprecated. See `nextCursor`.                                                                            |

### Record

The most useful fields on each returned record. The `Record` type exposes more — these are the ones you'll select most often.

| Field                     | Type              | Description                                                                                                                                                               |
| ------------------------- | ----------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `id`                      | `ID!`             | Unique identifier.                                                                                                                                                        |
| `uid`                     | `String!`         | Short, human-facing identifier.                                                                                                                                           |
| `rank`                    | `String`          | Opaque manual-order key within its list. Compare two records' ranks as strings; do not parse or generate one.                                                             |
| `title`                   | `String!`         | Record title.                                                                                                                                                             |
| `text`                    | `String!`         | Description as plain text.                                                                                                                                                |
| `html`                    | `String!`         | Description as HTML.                                                                                                                                                      |
| `startedAt`               | `DateTime`        | Start date.                                                                                                                                                               |
| `duedAt`                  | `DateTime`        | Due date.                                                                                                                                                                 |
| `timezone`                | `String`          | Timezone for the record's dates.                                                                                                                                          |
| `color`                   | `String`          | Color label.                                                                                                                                                              |
| `cover`                   | `String`          | Cover image URL.                                                                                                                                                          |
| `coverLocked`             | `Boolean`         | Whether the cover is locked from auto-updates.                                                                                                                            |
| `done`                    | `Boolean!`        | Completion state. There is no status enum — completion is this boolean.                                                                                                   |
| `completedAt`             | `DateTime`        | When the record was last marked complete.                                                                                                                                 |
| `archived`                | `Boolean!`        | Whether the record is archived.                                                                                                                                           |
| `createdAt`               | `DateTime!`       | Creation timestamp.                                                                                                                                                       |
| `updatedAt`               | `DateTime!`       | Last-update timestamp.                                                                                                                                                    |
| `createdBy`               | `User`            | The user who created the record. Select `fullName`/`email`, not `name`.                                                                                                   |
| `lastUpdatedActor`        | `TodoActor`       | Polymorphic actor (user, automation, API key, system, or form) that last updated the record. Nullable for older rows.                                                     |
| `commentCount`            | `Int!`            | Number of comments.                                                                                                                                                       |
| `checklistCount`          | `Int!`            | Total checklist items.                                                                                                                                                    |
| `checklistCompletedCount` | `Int!`            | Completed checklist items.                                                                                                                                                |
| `isRepeating`             | `Boolean!`        | Whether the record recurs.                                                                                                                                                |
| `repeating`               | `JSON`            | Recurrence configuration.                                                                                                                                                 |
| `reminder`                | `JSON`            | Reminder configuration.                                                                                                                                                   |
| `isRead`                  | `Boolean`         | Read state for the current user.                                                                                                                                          |
| `isSeen`                  | `Boolean`         | Seen state for the current user.                                                                                                                                          |
| `todoList`                | `RecordList!`     | The list this record belongs to.                                                                                                                                          |
| `todoLists`               | `[RecordList!]`   | All lists this record appears in (for cross-list records).                                                                                                                |
| `repeatingTodoList`       | `RecordList`      | The list a recurring record was generated into.                                                                                                                           |
| `users`                   | `[User!]!`        | Assigned users. Select `fullName`/`email`, not `name`.                                                                                                                    |
| `tags`                    | `[Tag!]!`         | Tags. Select `title`/`color` (a `Tag` has no `name`).                                                                                                                     |
| `checklists`              | `[Checklist!]!`   | Checklists on the record.                                                                                                                                                 |
| `customFields`            | `[CustomField!]!` | Custom-field values. Select value fields on each element (`name`, `type`, `value`, `text`, `number`, `checked`, `selectedOption { title }`, `selectedOptions { title }`). |
| `dependOn`                | `[Record!]`       | Records this one depends on (blocking).                                                                                                                                   |
| `dependBy`                | `[Record!]`       | Records that depend on this one.                                                                                                                                          |
| `timeTracking`            | `TimeTracking`    | Time-tracking summary.                                                                                                                                                    |

## Full example

Filter to open, high-priority records in two workspaces, due in 2026, sorted by due date then list title, with a rich selection set.

```graphql
query ListRecordsAdvanced {
  recordQueries {
    todos(
      filter: {
        companyIds: ["company_123"]
        projectIds: ["project_123", "project_456"]
        assigneeIds: ["user_123"]
        tagIds: ["tag_123"]
        showCompleted: false
        dueStart: "2026-01-01T00:00:00Z"
        dueEnd: "2026-12-31T23:59:59Z"
        search: "launch"
        excludeArchivedProjects: true
        fields: [
          {
            type: "CUSTOM_FIELD"
            customFieldId: "field_123"
            customFieldType: "SELECT_SINGLE"
            op: "IN"
            values: ["option_123", "option_456"]
          }
        ]
        op: AND
      }
      sort: [duedAt_ASC, todoListTitle_ASC]
      limit: 50
      skip: 0
    ) {
      items {
        id
        uid
        title
        text
        duedAt
        done
        completedAt
        todoList {
          id
          title
        }
        users {
          id
          fullName
          email
        }
        tags {
          id
          title
          color
        }
        customFields {
          id
          name
          type
          value
          selectedOption {
            title
          }
        }
        createdBy {
          id
          fullName
        }
      }
      pageInfo {
        totalPages
        totalItems
        page
        perPage
        hasNextPage
        hasPreviousPage
      }
    }
  }
}
```

## Archive scope

Archiving takes a record out of its list without deleting it (see [Archive a record](/api/records/archive-record)). The `archived` filter selects which side of that partition you read:

| `archived` value | Returns                                                           |
| ---------------- | ----------------------------------------------------------------- |
| omitted          | Active records only — archived records are excluded. **Default.** |
| `false`          | Active records only — identical to omitting it.                   |
| `true`           | Archived records only. Active records are excluded.               |

There is **no value that returns active and archived records together** in a single call — the filter is a partition, not an inclusion toggle, so each query reads one side or the other. To assemble a complete picture, run the query twice (once with `archived: false` or omitted, once with `archived: true`) and merge the two result sets client-side.

```graphql
query ArchivedRecords {
  recordQueries {
    todos(filter: { companyIds: ["company_123"], projectIds: ["project_123"], archived: true }) {
      items {
        id
        title
        archived
        archivedAt
      }
      pageInfo {
        totalItems
      }
    }
  }
}
```

<Callout variant="warning" title="Archived results need the view-archived permission">

`archived: true` is honored only for roles permitted to view archived records. A role without that permission is silently downgraded to the active scope — it gets active records back rather than an error — so `archived: true` can never leak archived rows to a caller who shouldn't see them.

</Callout>

## List all records in a workspace

To read every record in one workspace, filter by that workspace and page through the results. `companyIds` is always required; add the workspace to `projectIds` and omit `todoListIds` so the query spans every list:

```graphql
query AllWorkspaceRecords {
  recordQueries {
    todos(
      filter: { companyIds: ["company_123"], projectIds: ["project_123"] }
      limit: 500
      skip: 0
    ) {
      items {
        id
        title
        todoList {
          id
          title
        }
      }
      pageInfo {
        totalItems
        hasNextPage
      }
    }
  }
}
```

A few things to keep in mind:

- **Paginate to completion.** A page is capped at 500 (the `limit` ceiling). Increment `skip` by your page size until `pageInfo.hasNextPage` is `false`; `pageInfo.totalItems` gives you the full count up front so you can size the loop.
- **This returns active records only.** Archived records are excluded by default — see [Archive scope](#archive-scope). To include them, run the same query a second time with `archived: true` and combine the pages.
- **One query covers the whole workspace.** There's no per-list call to make — a single query with no `todoListIds` returns records from every list in the workspace.
- **Span workspaces or the whole org.** `projectIds` accepts several IDs to cover multiple workspaces at once; drop `projectIds` entirely to read across every workspace in the organizations named in `companyIds`.
- **Visibility still applies.** Records the caller can't see — restricted lists, assigned-only roles, tag-based rules — are filtered out silently rather than erroring.

## Cursor pagination

Offset pagination (`skip`) is simple, but it gets more expensive the deeper you page — reaching row 100,000 still means the database walks past the 99,999 rows before it. For large single-list scans, `filter.rankBefore` provides a keyset cursor that seeks directly to the page boundary through an index, so page 100 costs the same as page 1.

<Callout variant="warning" title="`after` has been removed">

The older `after` cursor only worked with `sort: [position_DESC]`. Position ordering for records is retired, so `after` now returns a `BAD_USER_INPUT` error on every call. Use `rankBefore` below, or `skip`.

</Callout>

`rankBefore` is opt-in and deliberately narrow. It is honored only when **all** of the following hold; violating any one returns a `BAD_USER_INPUT` error rather than silently falling back to offset mode:

- `filter.todoListIds` names exactly one list.
- `sort` is exactly one of `[rank_ASC]` or `[rank_DESC]`.
- `rankBefore` is not combined with `skip`.

To start a chain, run the first page with `sort` and `todoListIds` set and no `rankBefore`. Select `rankPage { status generation }` alongside `items`. Take the last item's `rank` and `id`, plus that `generation`, and pass all three back as `rankBefore` on the next request. Keep going until a page returns fewer items than `limit`.

`generation` guards against a rank rebalance landing mid-scan. If the list's ranks are rewritten between pages, the server returns an empty page with `rankPage.status: RESET_REQUIRED` and the new `generation`, instead of silently skipping or repeating records. Restart the chain from page 1 when you see that.

```graphql
query RankPage {
  recordQueries {
    todos(
      filter: {
        companyIds: ["company_123"]
        todoListIds: ["list_123"]
        rankBefore: { rank: "a0V", id: "record_456", generation: 3 }
      }
      sort: [rank_DESC]
      limit: 100
    ) {
      items {
        id
        title
        rank
      }
      rankPage {
        status
        generation
      }
    }
  }
}
```

## Custom-field filtering

`TodosFilter.fields` is typed `JSON`. Each entry must include a `type` discriminator. The query layer routes on `type`:

| `type`             | Filters by                                                                                                             |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------- |
| `CUSTOM_FIELD`     | A custom field's value.                                                                                                |
| `FIELD`            | A built-in record field. Only `field: "id"` with `op: "NIN"` is supported.                                             |
| `TITLE`            | The record title, with `IS`, `NOT`, `CONTAINS`, or `NOT_CONTAINS` on a non-empty string.                               |
| `DESCRIPTION`      | The description text, with the same operators as `TITLE`.                                                              |
| `DUEDATE`          | The record's due date.                                                                                                 |
| `TIME_IN_LIST`     | Time spent in a named list (by list ID or title). See [Query record time tracking](/api/records/record-time-tracking). |
| `RELATIVE_DUEDATE` | A due date relative to now (e.g. "overdue", "due this week").                                                          |
| `RELATIVE_DATE`    | A date value relative to now.                                                                                          |

An entry the API cannot route — a missing or unknown `type`, a type with no filter semantics, an operator the type does not support — contributes a condition that matches nothing: inside an `AND` block it makes the whole block return no records, and inside an `OR` block it is ignored. The entry never disappears from the filter, and it never raises an error.

A `CUSTOM_FIELD` entry has this shape:

```json
{
  "type": "CUSTOM_FIELD",
  "customFieldId": "field_123",
  "customFieldType": "SELECT_SINGLE",
  "op": "IN",
  "values": ["option_123", "option_456"]
}
```

| Key               | Type            | Description                                                                                                                                                                |
| ----------------- | --------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `type`            | `String`        | Must be `"CUSTOM_FIELD"`.                                                                                                                                                  |
| `customFieldId`   | `String`        | The custom field's ID.                                                                                                                                                     |
| `customFieldType` | `String`        | One of the `CustomFieldType` enum values (below). Determines how the value is matched.                                                                                     |
| `op`              | `String`        | A `FilterComparisonOperator`: `IS`, `NOT`, `EQ`, `NE`, `IN`, `NIN`, `GT`, `GTE`, `LT`, `LTE`, `CONTAINS`, `NOT_CONTAINS`. Which operators apply depends on the field type. |
| `values`          | depends on type | Option IDs for selects, a number for numeric types, a boolean for `CHECKBOX`, a string for text types.                                                                     |

### Filterable custom-field types

`customFieldType` must be a `CustomFieldType` enum value. These types can be filtered:

`TEXT_SINGLE`, `TEXT_MULTI`, `URL`, `EMAIL`, `PHONE`, `UNIQUE_ID` (text matching), `NUMBER`, `CURRENCY`, `PERCENT`, `RATING`, `FORMULA` (numeric comparison), `CHECKBOX` (`IS true` / `IS false`), `SELECT_SINGLE`, `SELECT_MULTI` (option matching), `COUNTRY` (see below), `DATE`, `ASSIGNEE`, `REFERENCE`, `LOOKUP`, and `ROLLUP`, plus:

| Type                  | How it filters                                                                                                                                                                                                                    |
| --------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `REFERENCED_BY`       | Record IDs with `IN`/`NIN`. `IS` with an empty value matches records with no references; `NOT` with an empty value matches records with at least one. An `NIN` whose IDs match nothing (for example `[""]`) matches every record. |
| `LOCATION`            | `IS`/`NOT` with an empty value (has / has no location), or `WITHIN` with `[latitude, longitude, radiusKm]`.                                                                                                                       |
| `FILE`                | `IS`/`NOT` with an empty value (has / has no files).                                                                                                                                                                              |
| `CURRENCY_CONVERSION` | Numeric comparison (`EQ`, `NE`, `GT`, `GTE`, `LT`, `LTE`) on the converted amount.                                                                                                                                                |
| `TABLE`               | `CONTAINS`/`NOT_CONTAINS` on the table rows' cell text.                                                                                                                                                                           |
| `TIME_IN_VALUE`       | `GTE`/`LTE` on a time-tracking custom field's duration.                                                                                                                                                                           |

`TIME_DURATION` and `BUTTON` have no filter semantics: an entry with one of these types contributes a condition that matches nothing (see above).

`COUNTRY` values match as a plain substring: `%` and `_` are ordinary characters, not wildcards.

## Group filtering

For mixed AND/OR logic, supply `groups`. **When `groups` is present, the flat `TodosFilter` fields are ignored.** Each group is a `TodoFilterGroupInput` with its own internal operator (`op`), and adjacent groups are linked by `groupLinks`.

```graphql
query ListRecordsByGroups {
  recordQueries {
    todos(
      filter: {
        companyIds: ["company_123"]
        groups: [
          { op: AND, tagIds: ["tag_123"], showCompleted: false }
          { op: OR, recordName: "launch", recordNameOp: CONTAINS }
        ]
        groupLinks: [AND]
      }
      limit: 50
    ) {
      items {
        id
        title
      }
      pageInfo {
        totalItems
      }
    }
  }
}
```

`TodoFilterGroupInput` accepts the same assignee/tag/list/date/existence fields as the flat filter, plus group-only conditions:

| Field                        | Type                       | Description                                                                                               |
| ---------------------------- | -------------------------- | --------------------------------------------------------------------------------------------------------- |
| `op`                         | `FilterLogicalOperator`    | How conditions combine within this group.                                                                 |
| `completedStart`             | `DateTime`                 | Completed on or after this (latest mark-complete timestamp on currently-done records).                    |
| `completedEnd`               | `DateTime`                 | Completed on or before this.                                                                              |
| `recordName`                 | `String`                   | Match a substring anywhere in the record title.                                                           |
| `recordNameOp`               | `FilterComparisonOperator` | Operator for `recordName` (e.g. `CONTAINS`, `EQ`).                                                        |
| `lastUpdatedByUserIds`       | `[String!]`                | Records last updated by any of these users.                                                               |
| `lastUpdatedByAutomationIds` | `[String!]`                | Records last updated by any of these automations.                                                         |
| `lastUpdatedByActorTypes`    | `[ActorType!]`             | Records whose last-update actor is one of these types: `USER`, `AUTOMATION`, `API_KEY`, `SYSTEM`, `FORM`. |

The three `lastUpdatedBy*` axes compose with OR — a record matches if it satisfies any supplied axis. `fields` works exactly as in [Custom-field filtering](#custom-field-filtering).

## Errors

This query degrades gracefully: an inaccessible workspace or a non-existent record ID inside an organization you can access simply contributes no rows, rather than raising an error.

| Code                       | When                                                                                                                                  |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| `UNAUTHENTICATED`          | The request carries no valid credentials.                                                                                             |
| `FORBIDDEN`                | The token is valid but is not a member of the requested organization, or the organization is inactive.                                |
| `BAD_USER_INPUT`           | A malformed request — an `after` value, an invalid `rankBefore` payload, or a filter shape the API cannot parse.                      |
| `UNSUPPORTED_RECORD_QUERY` | A condition in scope — for example a role's record filter — is one the record engine cannot evaluate. `extensions.reason` names it.   |
| `USE_DATABASES_API`        | The workspace's own table is not available to this query. Read that workspace's records through the `/v1/databases` REST API instead. |

## Permissions

The caller must be authenticated and a member of every organization in `companyIds`; the organization must be active. Beyond that, visibility is scoped per user:

- Records in workspaces the user can't access are excluded.
- Users restricted to assigned-only records see only their own.
- Hidden lists (per role configuration) are excluded automatically.
- Tag-based access rules further narrow results.
- A record that lives in several workspaces is visible when **at least one** of its workspaces grants the caller access; reading a single record by ID follows the same rule. An edit, by contrast, is judged in the workspace named by the `blue-workspace-id` header, and the record must live there.

This filtering is applied silently — restricted records are absent from `items`, not flagged.

## Related

- [Update a record](/api/records/update-record)
- [Toggle record status](/api/records/toggle-record-status)
- [Move a record between lists](/api/records/move-record-list)
- [Manage assignees](/api/records/assignees)
- [Manage tags](/api/records/tags)
- [List custom fields](/api/custom-fields/list-custom-fields)
- [Custom field values](/api/custom-fields/custom-field-values)
