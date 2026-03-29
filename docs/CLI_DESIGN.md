# ReproDocker Doctor — CLI インターフェース設計書

**Version:** 1.0.0-draft
**Date:** 2026-03-29

---

## 1. コマンド体系

```mermaid
graph TD
    ROOT["reprodoctor"] --> RUN["run"]
    ROOT --> DIFF["diff"]
    ROOT --> BADGE["badge"]
    ROOT --> FIX["fix"]
    ROOT --> REPORT["report"]
    ROOT --> VERSION["version"]
    ROOT --> INIT["init"]

    RUN --- RUN_DESC["フル診断<br/>(ビルド+比較+分類+提案)"]
    DIFF --- DIFF_DESC["既存イメージ比較"]
    BADGE --- BADGE_DESC["バッジ生成"]
    FIX --- FIX_DESC["修正提案/PR作成"]
    REPORT --- REPORT_DESC["レポート再生成"]
    INIT --- INIT_DESC["設定ファイル生成"]
```

---

## 2. コマンド詳細

### 2.1 `reprodoctor run` — フル診断

メインコマンド。Dockerfileから2回ビルドし、差分を分析してレポートを生成する。

```
reprodoctor run [flags]
```

**フラグ:**

| フラグ         | 短縮 | デフォルト         | 説明                                  |
| -------------- | ---- | ------------------ | ------------------------------------- |
| `--dockerfile` | `-f` | `Dockerfile`       | Dockerfileパス                        |
| `--context`    | `-c` | `.`                | ビルドコンテキスト                    |
| `--builder`    | `-b` | `buildkit`         | ビルダー (`buildkit`, `docker`)       |
| `--format`     |      | `markdown`         | 出力形式 (`markdown`, `html`, `json`) |
| `--output`     | `-o` | `-` (stdout)       | 出力先ファイルパス                    |
| `--build-arg`  |      |                    | ビルド引数 (複数指定可)               |
| `--platform`   |      |                    | ターゲットプラットフォーム            |
| `--delay`      |      | `0s`               | 2回目ビルドまでの待機時間             |
| `--threshold`  | `-t` | `0`                | スコア閾値 (下回ると exit 1)          |
| `--llm`        |      | `false`            | LLM要約を有効化                       |
| `--no-cleanup` |      | `false`            | ビルドイメージを削除しない            |
| `--verbose`    | `-v` | `false`            | 詳細ログ出力                          |
| `--config`     |      | `reprodoctor.yaml` | 設定ファイルパス                      |

**実行例:**

```bash
# 基本的な診断
reprodoctor run -f Dockerfile .

# 閾値付き (CI向け)
reprodoctor run -f Dockerfile . --threshold 90

# HTML出力
reprodoctor run -f Dockerfile . --format html -o report.html

# LLM有効
reprodoctor run -f Dockerfile . --llm

# ビルド引数指定
reprodoctor run -f Dockerfile . --build-arg GO_VERSION=1.22
```

**実行フロー:**

```mermaid
sequenceDiagram
    participant U as User
    participant CLI as CLI
    participant O as Orchestrator
    participant BE as Build Engine
    participant DE as Diff Engine
    participant CE as Classifier
    participant PE as Prescriber
    participant SE as Scorer
    participant RE as Reporter

    U->>CLI: reprodoctor run -f Dockerfile .
    CLI->>O: RunRequest

    O->>BE: Build(request)
    Note over BE: Build #1 (--no-cache)
    Note over BE: Build #2 (--no-cache)
    BE-->>O: BuildResult{img1, img2}

    O->>DE: Diff(img1, img2)
    DE-->>O: StructuredDiff

    O->>CE: Classify(diff)
    CE-->>O: ClassificationResult

    O->>PE: Prescribe(classification)
    PE-->>O: PrescriptionList

    O->>SE: Score(diff, classification)
    SE-->>O: ScoreResult

    O->>RE: Generate(all results)
    RE-->>O: Report

    O-->>CLI: RunResult
    CLI-->>U: レポート出力

    Note over CLI: score < threshold ? exit 1 : exit 0
```

### 2.2 `reprodoctor diff` — 既存イメージ比較

既にビルド済みの2つのイメージを比較する。

```
reprodoctor diff <image1> <image2> [flags]
```

**フラグ:**

| フラグ        | 短縮 | デフォルト | 説明          |
| ------------- | ---- | ---------- | ------------- |
| `--format`    |      | `markdown` | 出力形式      |
| `--output`    | `-o` | `-`        | 出力先        |
| `--threshold` | `-t` | `0`        | スコア閾値    |
| `--llm`       |      | `false`    | LLM要約有効化 |

**実行例:**

```bash
# 2つのイメージを比較
reprodoctor diff myapp:build-1 myapp:build-2

# JSON出力
reprodoctor diff myapp:v1.0 myapp:v1.0-rebuild --format json
```

### 2.3 `reprodoctor badge` — バッジ生成

ReproScoreバッジのSVGを生成する。

```
reprodoctor badge [flags]
```

**フラグ:**

| フラグ          | 短縮 | デフォルト | 説明                                                    |
| --------------- | ---- | ---------- | ------------------------------------------------------- |
| `--score`       | `-s` |            | スコア値（直接指定）                                    |
| `--from-report` |      |            | JSON レポートファイルから読み取り                       |
| `--output`      | `-o` | `-`        | SVG出力先                                               |
| `--style`       |      | `flat`     | バッジスタイル (`flat`, `flat-square`, `for-the-badge`) |

**実行例:**

```bash
# レポートからバッジ生成
reprodoctor badge --from-report report.json -o badge.svg

# スコア直接指定
reprodoctor badge --score 95 -o badge.svg
```

**バッジ出力イメージ:**

```
┌──────────────────────────────────────┐
│  Repro Score  │  95 - mostly repro   │
└──────────────────────────────────────┘
```

### 2.4 `reprodoctor fix` — 修正提案/PR作成

分析結果に基づいてDockerfileの修正を提案し、オプションでPRを作成する。

```
reprodoctor fix [flags]
```

**フラグ:**

| フラグ          | 短縮 | デフォルト        | 説明                       |
| --------------- | ---- | ----------------- | -------------------------- |
| `--from-report` |      |                   | JSONレポートから修正案生成 |
| `--dockerfile`  | `-f` | `Dockerfile`      | 対象Dockerfile             |
| `--create-pr`   |      | `false`           | GitHubにPR作成             |
| `--dry-run`     |      | `false`           | 修正内容を表示のみ         |
| `--llm`         |      | `false`           | LLMでPR文面生成            |
| `--branch`      |      | `reprodoctor/fix` | PR用ブランチ名             |

**実行例:**

```bash
# 修正案の表示のみ
reprodoctor fix -f Dockerfile --dry-run

# PR自動作成
reprodoctor fix -f Dockerfile --create-pr --llm

# レポートから修正
reprodoctor fix --from-report report.json --create-pr
```

### 2.5 `reprodoctor report` — レポート再生成

保存されたJSONレポートから別形式のレポートを生成する。

```
reprodoctor report [flags]
```

**フラグ:**

| フラグ     | 短縮 | デフォルト | 説明             |
| ---------- | ---- | ---------- | ---------------- |
| `--input`  | `-i` |            | 入力JSONレポート |
| `--format` |      | `markdown` | 出力形式         |
| `--output` | `-o` | `-`        | 出力先           |

### 2.6 `reprodoctor init` — 設定ファイル生成

プロジェクトに `reprodoctor.yaml` を生成する。

```
reprodoctor init [flags]
```

---

## 3. 終了コード

| コード | 意味                                                    |
| ------ | ------------------------------------------------------- |
| `0`    | 正常終了（スコアが閾値以上、または閾値未設定）          |
| `1`    | スコアが閾値未満                                        |
| `2`    | ビルドエラー                                            |
| `3`    | 差分比較エラー                                          |
| `10`   | 前提条件エラー（Docker未起動、diffoci未インストール等） |
| `11`   | 設定ファイルエラー                                      |

---

## 4. 出力フォーマット例

### 4.1 Markdown レポート（stdout）

````markdown
# 🔬 ReproDocker Doctor Report

## Repro Score: 78 / 100 — partially reproducible

| Category       | Count    | Impact |
| -------------- | -------- | ------ |
| TS (Timestamp) | 42 files | 15.2%  |
| PKG (Package)  | 3 files  | 5.8%   |
| ORD (Ordering) | 12 files | 1.0%   |
| UNK (Unknown)  | 1 file   | 0.1%   |

## 📋 Top Issues

### 1. Timestamp Differences (42 files)

File mtimes differ between builds. This is the most common source
of non-reproducibility.

**Affected files (top 5):**

- `/usr/lib/python3.11/...` (mtime only)
- `/var/cache/apt/...` (mtime only)
- ...

### 2. Package Resolution (3 files)

Package versions resolved differently between builds.

**Affected:**

- `libssl3` (3.0.13-1 vs 3.0.13-2)
- ...

## 💊 Prescriptions

### Fix #1: Set SOURCE_DATE_EPOCH (Impact: -15.2% diff)

```dockerfile
# Before
FROM python:3.11

# After
ARG SOURCE_DATE_EPOCH=0
FROM python:3.11
ENV SOURCE_DATE_EPOCH=${SOURCE_DATE_EPOCH}
```
````

### Fix #2: Pin package versions (Impact: -5.8% diff)

```dockerfile
# Before
RUN apt-get install -y libssl3

# After
RUN apt-get install -y libssl3=3.0.13-1
```

## 📚 References

- [SOURCE_DATE_EPOCH spec](https://reproducible-builds.org/specs/source-date-epoch/)
- [BuildKit reproducible builds](https://github.com/moby/buildkit/blob/master/docs/build-repro.md)

````

### 4.2 JSON出力スキーマ

```json
{
  "version": "1",
  "timestamp": "2026-03-29T12:00:00Z",
  "score": {
    "repro_score": 78,
    "grade": "C",
    "label": "partially reproducible",
    "color": "#dfb317",
    "matched_bytes": 156000000,
    "total_bytes": 200000000,
    "category_impact": {
      "TS": 15.2,
      "PKG": 5.8,
      "ORD": 1.0,
      "UNK": 0.1
    }
  },
  "build": {
    "dockerfile": "Dockerfile",
    "builder": "buildkit",
    "snapshot": { ... }
  },
  "classification": {
    "categories": { ... },
    "summary": { ... }
  },
  "prescriptions": [ ... ],
  "diff_summary": { ... }
}
````

---

## 5. GitHub Action 利用例

```yaml
# .github/workflows/repro-check.yml
name: Reproducibility Check
on:
    pull_request:
        paths:
            - "Dockerfile"
            - "docker/**"

jobs:
    repro-check:
        runs-on: ubuntu-latest
        steps:
            - uses: actions/checkout@v4

            - name: Run ReproDocker Doctor
              uses: reprodoctor/action@v1
              with:
                  dockerfile: Dockerfile
                  threshold: 90
                  format: markdown
                  comment-on-pr: true
              env:
                  GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

**PRコメント例:**

```mermaid
flowchart LR
    PR["PR #42:<br/>Update dependencies"] --> CHECK["reprodoctor<br/>GitHub Action"]
    CHECK --> COMMENT["PR Comment:<br/>Repro Score 78/100<br/>+ 詳細レポート"]
    CHECK --> STATUS["Status Check:<br/>❌ Below threshold (90)"]
```

---

## 6. インタラクティブ出力（ターミナル）

```
$ reprodoctor run -f Dockerfile .

🔨 Building image #1... done (45s)
🔨 Building image #2... done (43s)
🔍 Comparing images... done (3s)
📊 Classifying differences... done (0.2s)
💊 Finding prescriptions... done (0.1s)
📈 Calculating score... done (0.1s)

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  ReproDocker Doctor Report
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

  Repro Score: 78 / 100
  Grade: C (partially reproducible)

  Categories:
    TS  Timestamp     42 files  ████████████░░░  15.2%
    PKG Package        3 files  ████░░░░░░░░░░░   5.8%
    ORD Ordering       12 files ██░░░░░░░░░░░░░   1.0%
    UNK Unknown         1 file  ░░░░░░░░░░░░░░░   0.1%

  Top Prescription:
    → Set SOURCE_DATE_EPOCH (estimated improvement: +15%)

  Full report: reprodoctor run --format html -o report.html
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```
