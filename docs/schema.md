# Schema

`cvx` reads and writes CV and cover letter data in **TOML** or **YAML** (detected from the file extension configured in `cvx.toml`). In BYOK mode (`cvx build -m <model>`), output is validated against `schema/schema.json` via Pydantic before writing to disk.

When `cvx build -m` writes a file, it prepends an editor schema directive so editors provide autocompletion and inline validation:

- TOML: `#:schema ../schema/schema.json`
- YAML: `# yaml-language-server: $schema=../schema/schema.json`

The layout below is the one built into `cvx`. Your own `schema/schema.json` replaces it when present, and may differ.

See [Schema Validation](architecture.md#schema-validation) for how `cvx` validates model output against `schema/schema.json`.

## CV Structure

Everything sits directly under `[cv]`. Unknown keys there are rejected.

```toml
#:schema ../schema/schema.json

[cv]
name = "Jane Doe"
headline = "Staff Systems Engineer"
location = "San Francisco, CA"
email = "jane@example.com"
phone = "+1-555-0100"
website = "https://janedoe.dev"
keywords = ["Go", "Distributed Systems", "PostgreSQL"]
values = ["Ownership", "Clarity"]
hobbies = ["Climbing"]
references = "Available on request"

[cv.summary]
text = "Systems engineer focused on storage and query engines."

[[cv.profiles]]
network = "GitHub"
username = "jdoe"
```

`motivation` has the same form as `summary`; `address` is a string.

### Entries

**`experience`**, **`education`**, **`courses`** and **`awards`** share one entry type, in which every field is optional:

```toml
[[cv.experience]]
company = "Acme Corp"
position = "Staff Engineer"
location = "Remote"
start_date = "2022-03"
end_date = "present"
summary = "Core storage and query runtime."
highlights = [
  "Cut p99 query latency by 40% across 120 shards",
  "Led migration from monolith to Go services",
]

[[cv.education]]
institution = "State University"
degree = "M.S."
area = "Computer Science"
start_date = 2016
end_date = 2018
```

Fields: `name`, `title`, `company`, `position`, `institution`, `area`, `degree`, `location`, `start_date`, `end_date`, `date` (alternative single date), `summary`, `highlights`. Extra fields are allowed.

**`skills`** — `group` and `items` required; `items` is a string or a list:

```toml
[[cv.skills]]
group = "Languages"
items = ["Go", "Python", "Rust", "SQL"]
```

**`publications`** — `title` required:

```toml
[[cv.publications]]
title = "Consistent Hashing at Scale"
authors = ["Jane Doe", "Alex Kim"]
journal = "Systems Review"
date = 2023
doi = "10.1234/sr.2023.001"
url = "https://example.org/paper"
summary = "Low-overhead rebalancing under node churn."
```

## Letter Structure

```toml
#:schema ../schema/schema.json

[letter.sender]
name = "Jane Doe"
email = "jane@example.com"
phone = "+1-555-0100"
address = "123 Main St, San Francisco, CA"
linkedin = "jdoe"
github = "jdoe"

[letter.recipient]
name = "Hiring Manager"
title = "Engineering Director"
company = "Acme Corp"
address = "456 Market St, San Francisco, CA"

[letter.metadata]
date = "auto" # or "YYYY-MM-DD"
position_applied = "Staff Systems Engineer"

[letter.content]
salutation = "Dear Hiring Manager"
opening = "I am writing to apply for the Staff Systems Engineer role."
closing = "Thank you for your time and consideration."

[[letter.content.body]]
paragraph = "Over the past six years I have built storage systems in Go..."
```

Required fields:

- `letter.sender`: `name`, `email`
- `letter.recipient`: `name`, `company`, `address`
- `letter.metadata`: `date` (`"YYYY-MM-DD"` or `"auto"`)
- `letter.content`: `salutation`, `opening`, `closing` (`body` is optional)

## Field Types

- **Date:** `"YYYY-MM"` string, `YYYY` integer, or omitted.
- **ExactDate (`end_date`):** `"YYYY-MM"`, `YYYY`, `"present"`, or omitted.
- **Multi-value contact fields:** `email`, `phone`, and `website` accept either a single string or a string array.
