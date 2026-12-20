# 工具

[English](en/tools.md)

仓库的 `scripts/` 目录下提供一些辅助脚本。

## upload-ratings.py

把本地评分 JSON 上传到 Bangumi。默认只预览差异，传入 `--do` 才写入。

```bash
uv run scripts/upload-ratings.py ratings.json --user <用户名> --token <令牌>
uv run scripts/upload-ratings.py ratings.json --user <用户名> --token <令牌> --do
```

输入 JSON 仅支持如下格式：

```json
{
  "311": { "status": 2, "score": 8 },
  "302": { "status": 3, "score": 0 }
}
```

- `status` 取值为 1 到 5，分别对应想看、看过、在看、搁置、抛弃
- `score` 为 0 到 10 的整数，为 0 时清除远端评分
- 代理跟随系统或环境变量
