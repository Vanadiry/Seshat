# Tools

> This document is machine-translated from the Chinese original. [中文](../tools.md)

The `scripts/` directory contains some helper scripts.

## upload-ratings.py

Upload a local ratings JSON file to Bangumi. By default it only previews differences; pass `--do` to write changes.

```bash
uv run scripts/upload-ratings.py ratings.json --user <username> --token <token>
uv run scripts/upload-ratings.py ratings.json --user <username> --token <token> --do
```

The input JSON supports only the following format:

```json
{
  "311": { "status": 2, "score": 8 },
  "302": { "status": 3, "score": 0 }
}
```

- `status` ranges from 1 to 5, corresponding to wish, completed, watching, on hold, and dropped
- `score` is an integer from 0 to 10; 0 clears the remote rating
- Proxy follows the system or environment variables
