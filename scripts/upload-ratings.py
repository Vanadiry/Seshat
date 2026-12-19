#!/usr/bin/env python3
# /// script
# requires-python = ">=3.10"
# dependencies = []
# ///
"""把本地评分 JSON 上传到 Bangumi"""

import argparse
import http.client
import json
import queue
import sys
import threading
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime
from pathlib import Path

BASE = "https://api.bgm.tv"
USER_AGENT = "Vanadiry/seshat-rating-sync (https://github.com/Vanadiry/Seshat)"
TIMEOUT = 30
TIMEOUT_RETRIES = 2
CONCURRENCY = 4
STATUS_NAMES = {1: "想看", 2: "看过", 3: "在看", 4: "搁置", 5: "抛弃"}


class SyncError(Exception):
    pass


def _decode_body(raw):
    text = raw.decode("utf-8", "replace").strip()
    if not text:
        return None
    try:
        return json.loads(text)
    except ValueError:
        return text


def request(method, path, token, payload=None):
    """发起 API 请求，仅对普通超时重试 2 次，其余错误即时抛出"""
    data = None
    headers = {
        "Authorization": f"Bearer {token}",
        "User-Agent": USER_AGENT,
        "Accept": "application/json",
    }
    if payload is not None:
        data = json.dumps(payload).encode("utf-8")
        headers["Content-Type"] = "application/json"

    last_timeout = None
    for attempt in range(TIMEOUT_RETRIES + 1):
        req = urllib.request.Request(
            BASE + path, data=data, headers=headers, method=method
        )
        try:
            with urllib.request.urlopen(req, timeout=TIMEOUT) as resp:
                return resp.status, _decode_body(resp.read())
        except urllib.error.HTTPError as exc:
            try:
                body = exc.read().decode("utf-8", "replace").strip()
            except OSError:
                body = ""
            if exc.code == 429:
                raise SyncError(f"Bangumi 限流，HTTP 429: {body[:500]}") from exc
            raise SyncError(f"HTTP {exc.code} {method} {path}: {body[:500]}") from exc
        except urllib.error.URLError as exc:
            if isinstance(exc.reason, TimeoutError):
                last_timeout = exc
            else:
                raise SyncError(f"网络请求失败: {exc.reason}") from exc
        except TimeoutError as exc:
            last_timeout = exc
        except http.client.HTTPException as exc:
            raise SyncError(f"网络请求失败: {exc}") from exc

        if attempt < TIMEOUT_RETRIES:
            time.sleep(1)

    raise SyncError(
        f"请求超时，已重试 {TIMEOUT_RETRIES} 次: {method} {path}: {last_timeout}"
    )


def _no_duplicate_keys(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise SyncError(f"JSON 中存在重复键: {key}")
        result[key] = value
    return result


def load_ratings(path):
    try:
        text = Path(path).read_text(encoding="utf-8")
    except OSError as exc:
        raise SyncError(f"未能读取评分文件: {exc}") from exc
    try:
        raw = json.loads(text, object_pairs_hook=_no_duplicate_keys)
    except SyncError:
        raise
    except ValueError as exc:
        raise SyncError(f"JSON 解析失败: {exc}") from exc
    if not isinstance(raw, dict):
        raise SyncError(f"JSON 顶层不合法，应当为对象，实际为 {type(raw).__name__}")

    ratings = {}
    for key, value in raw.items():
        if not isinstance(key, str) or not key.isdigit():
            raise SyncError(f"条目 ID 不合法: {key!r}")
        sid = int(key)
        if sid <= 0:
            raise SyncError(f"条目 ID 不合法: {key!r}")
        if sid in ratings:
            raise SyncError(f"条目 ID 重复: {key}")
        if not isinstance(value, dict):
            raise SyncError(
                f"条目 {sid} 不合法，应当为对象，实际为 {type(value).__name__}"
            )
        if set(value.keys()) != {"status", "score"}:
            raise SyncError(f"条目 {sid} 不合法，应当仅含 status 和 score 字段")
        status = value["status"]
        if (
            isinstance(status, bool)
            or not isinstance(status, int)
            or not 1 <= status <= 5
        ):
            raise SyncError(f"条目 {sid} 的 status 不合法，应当为 1-5 的整数")
        score = value["score"]
        if (
            isinstance(score, bool)
            or not isinstance(score, int)
            or not 0 <= score <= 10
        ):
            raise SyncError(f"条目 {sid} 的 score 不合法，应当为 0-10 的整数")
        ratings[sid] = {"status": status, "score": score}
    return ratings


def fetch_collections(user, token):
    items = []
    offset = 0
    total = None
    encoded_user = urllib.parse.quote(user, safe="")
    while True:
        path = f"/v0/users/{encoded_user}/collections?limit=50&offset={offset}"
        code, page = request("GET", path, token)
        if code != 200:
            raise SyncError(f"拉取远端收藏失败: HTTP {code}")
        if not isinstance(page, dict):
            raise SyncError("拉取远端收藏失败：响应格式异常")
        batch = page.get("data")
        if not isinstance(batch, list):
            raise SyncError("拉取远端收藏失败：响应缺少 data 数组")
        items.extend(batch)
        if isinstance(page.get("total"), int):
            total = page["total"]
        offset += len(batch)
        if not batch:
            break
        if total is not None and offset >= total:
            break
        if total is None and len(batch) < 50:
            break
    return items


def index_remote(items):
    remote = {}
    for item in items:
        if not isinstance(item, dict):
            raise SyncError("远端收藏数据格式异常")
        try:
            sid = int(item["subject_id"])
        except (KeyError, TypeError, ValueError) as exc:
            raise SyncError(f"远端收藏数据缺少 subject_id: {item!r}") from exc
        remote[sid] = {
            "status": int(item.get("type") or 0),
            "rate": int(item.get("rate") or 0),
        }
    return remote


def build_plan(ratings, remote):
    plan = []
    for sid in sorted(ratings):
        want = ratings[sid]
        cur = remote.get(sid)
        if cur is None:
            payload = {"type": want["status"]}
            if want["score"] != 0:
                payload["rate"] = want["score"]
            plan.append(
                {
                    "id": sid,
                    "action": "create",
                    "want": want,
                    "current": None,
                    "payload": payload,
                    "changes": [
                        f"status={want['status']} {STATUS_NAMES[want['status']]}",
                        f"score={_fmt_score(want['score'])}",
                    ],
                }
            )
            continue

        cur_status = cur["status"]
        cur_score = cur["rate"]
        want_score = want["score"]
        status_changed = cur_status != want["status"]
        score_changed = cur_score != want_score
        if not status_changed and not score_changed:
            plan.append(
                {
                    "id": sid,
                    "action": "skip",
                    "want": want,
                    "current": cur,
                    "payload": None,
                    "changes": [],
                }
            )
            continue

        payload = {"type": want["status"]}
        if want_score != 0:
            payload["rate"] = want_score
        elif score_changed:
            payload["rate"] = 0
        changes = []
        if status_changed:
            changes.append(
                f"status {cur_status} 变为 {want['status']} "
                f"{STATUS_NAMES.get(want['status'], want['status'])}"
            )
        if score_changed:
            changes.append(
                f"score {_fmt_score(cur_score)} 变为 {_fmt_score(want_score)}"
            )
        plan.append(
            {
                "id": sid,
                "action": "update",
                "want": want,
                "current": cur,
                "payload": payload,
                "changes": changes,
            }
        )
    return plan


def _fmt_score(score):
    return str(score)


def format_change(item):
    return f"{item['action']:6} {item['id']:>8} " + ", ".join(item["changes"])


def write_backup(user, items):
    script_dir = Path(__file__).resolve().parent
    now = datetime.now()
    stem = f"bangumi-collections-backup-{now.strftime('%Y%m%d-%H%M%S')}"
    path = script_dir / f"{stem}.json"
    suffix = 1
    while path.exists():
        path = script_dir / f"{stem}-{suffix}.json"
        suffix += 1

    payload = {
        "user": user,
        "backed_up_at": now.astimezone().isoformat(timespec="seconds"),
        "total": len(items),
        "data": items,
    }
    try:
        path.write_text(
            json.dumps(payload, ensure_ascii=False, indent=2) + "\n",
            encoding="utf-8",
        )
    except OSError as exc:
        raise SyncError(f"未能备份远端收藏: {exc}") from exc
    return path


def apply_one(item, token):
    code, _ = request(
        "POST",
        f"/v0/users/-/collections/{item['id']}",
        token,
        item["payload"],
    )
    if not 200 <= code < 300:
        raise SyncError(f"HTTP {code}")
    return code


def run_apply(todo, token):
    jobs = queue.Queue()
    for item in todo:
        jobs.put(item)
    results = queue.Queue()
    stop = threading.Event()

    def worker():
        while not stop.is_set():
            try:
                item = jobs.get_nowait()
            except queue.Empty:
                return
            try:
                code = apply_one(item, token)
                results.put(("ok", item, code, None))
            except SyncError as exc:
                results.put(("err", item, None, exc))
                stop.set()
                return

    workers = [
        threading.Thread(target=worker, daemon=True)
        for _ in range(min(CONCURRENCY, len(todo)))
    ]
    for worker_thread in workers:
        worker_thread.start()

    completed = 0
    while completed < len(todo):
        kind, item, code, exc = results.get()
        if kind == "err":
            raise SyncError(f"{item['id']} 写入失败: {exc}") from exc
        completed += 1
        print(f"  {item['id']:>8} 写入成功，HTTP {code}")


def print_extras(remote, ratings):
    extras = sorted(set(remote) - set(ratings))
    if not extras:
        print("远端没有多余条目")
        return
    print(f"远端多余 {len(extras)} 条，仅报告，不删除：")
    for sid in extras:
        cur = remote[sid]
        score = cur["rate"]
        status = cur["status"]
        print(
            f"  {sid:>8} status={status} {STATUS_NAMES.get(status, status)} "
            f"score={_fmt_score(score)}"
        )


def main(argv=None):
    parser = argparse.ArgumentParser(description="把本地评分 JSON 上传到 Bangumi")
    parser.add_argument("ratings", help="评分 JSON 文件路径")
    parser.add_argument("--user", required=True, help="Bangumi 用户名")
    parser.add_argument("--token", required=True, help="Bangumi 访问令牌")
    parser.add_argument(
        "--do", action="store_true", help="真正写入远端，不传时只打印计划"
    )
    args = parser.parse_args(argv)

    user = args.user.strip()
    token = args.token.strip()
    if not user:
        raise SyncError("--user 为空")
    if not token:
        raise SyncError("--token 为空")

    ratings = load_ratings(args.ratings)
    remote_items = fetch_collections(user, token)
    remote = index_remote(remote_items)
    plan = build_plan(ratings, remote)

    counts = {"create": 0, "update": 0, "skip": 0}
    for item in plan:
        counts[item["action"]] += 1
        if item["action"] != "skip":
            print(format_change(item))
    print(
        f"计划：create={counts['create']} update={counts['update']} skip={counts['skip']}"
    )

    todo = [item for item in plan if item["action"] != "skip"]
    if not args.do:
        print("dry-run，未写入，传入 --do 才执行写入")
        print_extras(remote, ratings)
        return 0

    if todo:
        backup_path = write_backup(user, remote_items)
        print(f"远端收藏已备份：{backup_path}")
        print(f"开始写入 {len(todo)} 条，并发 {CONCURRENCY}")
        run_apply(todo, token)
        print(f"写入完成，成功 {len(todo)} 条")
    else:
        print("没有需要写入的条目")

    print_extras(remote, ratings)
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except SyncError as exc:
        print(f"错误：{exc}", file=sys.stderr)
        sys.exit(1)
    except KeyboardInterrupt:
        print("\n已中断", file=sys.stderr)
        sys.exit(130)
