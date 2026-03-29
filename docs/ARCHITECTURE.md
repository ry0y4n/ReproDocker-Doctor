# ReproDocker Doctor — アーキテクチャ設計書

**Version:** 1.0.0-draft
**Date:** 2026-03-29

---

## 1. システム全体アーキテクチャ

```mermaid
graph TB
    subgraph "CLI Layer"
        CLI["reprodoctor CLI<br/>(cobra/clap)"]
    end

    subgraph "Orchestrator Layer"
        ORCH["Run Orchestrator"]
    end

    subgraph "Core Engines"
        BUILD["Build Engine"]
        DIFF["Diff Engine"]
        CLASS["Classifier Engine"]
        PRESC["Prescription Engine"]
        SCORE["Scoring Engine"]
        REPORT["Report Engine"]
    end

    subgraph "Optional Engines"
        LLM["LLM Engine"]
        PR["PR Generator"]
    end

    subgraph "External Dependencies"
        BUILDKIT["BuildKit / buildx"]
        DIFFOCI["diffoci"]
        DOCKER["Docker Daemon"]
        OPENAI["LLM API<br/>(OpenAI etc.)"]
        GITHUB["GitHub API"]
    end

    subgraph "Data Layer"
        PRESCDB["処方箋 DB<br/>(YAML/TOML)"]
        RULES["分類ルール<br/>(YAML)"]
        TEMPLATES["レポートテンプレート"]
    end

    CLI --> ORCH
    ORCH --> BUILD
    ORCH --> DIFF
    ORCH --> CLASS
    ORCH --> PRESC
    ORCH --> SCORE
    ORCH --> REPORT
    ORCH -.-> LLM
    ORCH -.-> PR

    BUILD --> BUILDKIT
    BUILD --> DOCKER
    DIFF --> DIFFOCI
    CLASS --> RULES
    PRESC --> PRESCDB
    REPORT --> TEMPLATES
    LLM --> OPENAI
    PR --> GITHUB
```

---

## 2. コンポーネント詳細

### 2.1 CLI Layer

```mermaid
graph LR
    subgraph "CLI Commands"
        RUN["run<br/>フル診断"]
        DIFFC["diff<br/>既存イメージ比較"]
        BADGE["badge<br/>バッジ生成"]
        FIX["fix<br/>修正提案/PR作成"]
        REPORT["report<br/>レポート再生成"]
    end

    subgraph "Global Flags"
        F1["--dockerfile, -f"]
        F2["--context, -c"]
        F3["--output, -o"]
        F4["--format<br/>(md/html/json)"]
        F5["--builder<br/>(buildkit/docker)"]
        F6["--llm<br/>(enable LLM)"]
        F7["--threshold<br/>(score threshold)"]
    end
```

### 2.2 Build Engine

Dockerfileのビルドを2回実行し、タグ付きのOCIイメージを生成する。

```mermaid
sequenceDiagram
    participant O as Orchestrator
    participant BE as Build Engine
    participant BK as BuildKit
    participant D as Docker Daemon

    O->>BE: BuildRequest{dockerfile, context, buildArgs}
    BE->>BE: スナップショット記録<br/>(env, args, timestamps)

    BE->>BK: Build #1 (--no-cache)
    BK->>D: イメージ生成
    D-->>BK: image:reprodoctor-build-1
    BK-->>BE: Build #1 完了

    BE->>BK: Build #2 (--no-cache)
    BK->>D: イメージ生成
    D-->>BK: image:reprodoctor-build-2
    BK-->>BE: Build #2 完了

    BE-->>O: BuildResult{image1, image2, snapshot}
```

**設計方針:**

- `--no-cache` を強制して完全な再ビルドを保証
- ビルド間の待機時間をオプションで制御可能（`--delay`）
- SOURCE_DATE_EPOCHの有無を記録
- BuildKit repro policy fileの適用状態を検出

### 2.3 Diff Engine

diffociをラップし、構造化された差分データを返す。

```mermaid
sequenceDiagram
    participant O as Orchestrator
    participant DE as Diff Engine
    participant DI as diffoci

    O->>DE: DiffRequest{image1, image2}
    DE->>DI: diffoci diff image1 image2 --json
    DI-->>DE: Raw JSON diff
    DE->>DE: パース・正規化
    DE-->>O: StructuredDiff{layers[], files[], metadata}
```

**出力データ構造:**

```go
type StructuredDiff struct {
    ImageA      ImageInfo        `json:"image_a"`
    ImageB      ImageInfo        `json:"image_b"`
    IsIdentical bool             `json:"is_identical"`
    Layers      []LayerDiff      `json:"layers"`
    Files       []FileDiff       `json:"files"`
    Metadata    MetadataDiff     `json:"metadata"`
    RawSize     DiffSize         `json:"raw_size"`
}

type FileDiff struct {
    Path       string   `json:"path"`
    Type       string   `json:"type"` // added, removed, modified
    SizeA      int64    `json:"size_a"`
    SizeB      int64    `json:"size_b"`
    MtimeA     string   `json:"mtime_a,omitempty"`
    MtimeB     string   `json:"mtime_b,omitempty"`
    HashA      string   `json:"hash_a,omitempty"`
    HashB      string   `json:"hash_b,omitempty"`
}
```

### 2.4 Classifier Engine

差分データをルールベースでカテゴリに分類する。

```mermaid
flowchart TD
    INPUT["StructuredDiff"] --> LOOP["各 FileDiff を走査"]

    LOOP --> TS{"タイムスタンプのみ<br/>差異？"}
    TS -->|Yes| CAT_TS["TS: タイムスタンプ差異"]
    TS -->|No| PKG{"パッケージ管理<br/>パス？"}

    PKG -->|Yes| CAT_PKG["PKG: パッケージ解決差異"]
    PKG -->|No| ARC{"アーカイブ<br/>メタデータ？"}

    ARC -->|Yes| CAT_ARC["ARC: アーカイブメタデータ"]
    ARC -->|No| ORD{"内容同一で<br/>順序のみ差異？"}

    ORD -->|Yes| CAT_ORD["ORD: 順序差異"]
    ORD -->|No| NET{"ダウンロード<br/>由来ファイル？"}

    NET -->|Yes| CAT_NET["NET: ネットワーク由来"]
    NET -->|No| ENV{"環境変数/ホスト<br/>情報差異？"}

    ENV -->|Yes| CAT_ENV["ENV: 環境依存"]
    ENV -->|No| CAT_UNK["UNK: 未分類"]

    CAT_TS --> AGG["集約・統計"]
    CAT_PKG --> AGG
    CAT_ARC --> AGG
    CAT_ORD --> AGG
    CAT_NET --> AGG
    CAT_ENV --> AGG
    CAT_UNK --> AGG

    AGG --> OUTPUT["ClassificationResult"]
```

**ルール設計:**

```yaml
# rules/timestamp.yaml
- id: TS-001
  name: file_mtime_diff
  description: "ファイルのmtimeのみが異なる"
  match:
      condition: "file.hash_a == file.hash_b && file.mtime_a != file.mtime_b"
  category: TS
  severity: low

- id: TS-002
  name: layer_created_diff
  description: "レイヤの作成日時が異なる"
  match:
      condition: "layer.created_a != layer.created_b"
  category: TS
  severity: low
```

### 2.5 Prescription Engine

分類結果に対応する修正案を検索・提示する。

```mermaid
flowchart LR
    CR["ClassificationResult"] --> PE["Prescription Engine"]
    PE --> DB["処方箋 DB"]
    DB --> MATCH["マッチする処方箋を取得"]
    MATCH --> RANK["優先度でソート"]
    RANK --> OUT["PrescriptionList"]

    OUT --> DOCKERFILE["Dockerfile修正案"]
    OUT --> BUILDKIT["BuildKit設定修正案"]
    OUT --> CI["CI設定修正案"]
```

### 2.6 Scoring Engine

```mermaid
flowchart TD
    DIFF["StructuredDiff"] --> CALC["バイトレベル一致率計算"]
    CLASS["ClassificationResult"] --> WEIGHT["カテゴリ重み付け"]

    CALC --> BASE["Base Score<br/>(一致バイト/全体バイト × 100)"]
    WEIGHT --> DETAIL["カテゴリ別内訳"]

    BASE --> FINAL["Repro Score"]
    DETAIL --> FINAL

    FINAL --> BADGE["バッジ SVG 生成"]
    FINAL --> JSON["JSON 出力"]
```

**スコア計算式:**

```
BaseScore = (MatchedBytes / TotalBytes) × 100

CategoryImpact[cat] = CategoryDiffBytes[cat] / TotalDiffBytes × 100

ReproScore = BaseScore (0-100の整数)
```

**バッジカラーマップ:**

| スコア範囲 | 色               | ラベル                 |
| ---------- | ---------------- | ---------------------- |
| 100        | `#4c1` (緑)      | reproducible           |
| 90-99      | `#97CA00` (黄緑) | mostly reproducible    |
| 70-89      | `#dfb317` (黄)   | partially reproducible |
| 50-69      | `#fe7d37` (橙)   | low reproducibility    |
| 0-49       | `#e05d44` (赤)   | not reproducible       |

### 2.7 Report Engine

```mermaid
flowchart LR
    subgraph "Input"
        SR["ScoreResult"]
        CR["ClassificationResult"]
        PR["PrescriptionList"]
        LR2["LLM Summary<br/>(optional)"]
    end

    subgraph "Templates"
        TMD["Markdown テンプレート"]
        THTML["HTML テンプレート"]
        TJSON["JSON スキーマ"]
    end

    subgraph "Output"
        OMD["report.md"]
        OHTML["report.html"]
        OJSON["report.json"]
    end

    SR --> TMD
    CR --> TMD
    PR --> TMD
    LR2 -.-> TMD

    SR --> THTML
    CR --> THTML
    PR --> THTML

    SR --> TJSON
    CR --> TJSON
    PR --> TJSON

    TMD --> OMD
    THTML --> OHTML
    TJSON --> OJSON
```

---

## 3. データフロー全体図

```mermaid
flowchart TD
    START(["reprodoctor run -f Dockerfile ."])

    START --> BUILD["Build Engine"]
    BUILD --> |"image1, image2"| DIFF["Diff Engine"]
    DIFF --> |"StructuredDiff"| CLASS["Classifier Engine"]
    CLASS --> |"ClassificationResult"| PRESC["Prescription Engine"]
    PRESC --> |"PrescriptionList"| SCORE["Scoring Engine"]

    CLASS --> |"ClassificationResult"| SCORE
    DIFF --> |"StructuredDiff"| SCORE

    SCORE --> |"ScoreResult"| REPORT["Report Engine"]
    CLASS --> |"ClassificationResult"| REPORT
    PRESC --> |"PrescriptionList"| REPORT

    REPORT --> MD["Markdown"]
    REPORT --> HTML["HTML"]
    REPORT --> JSON["JSON"]

    SCORE -.-> LLM["LLM Engine"]
    CLASS -.-> LLM
    PRESC -.-> LLM
    LLM -.-> REPORT
    LLM -.-> PRGEN["PR Generator"]
    PRGEN -.-> GHPR["GitHub PR"]

    style BUILD fill:#4ECDC4,color:#000
    style DIFF fill:#45B7D1,color:#000
    style CLASS fill:#96CEB4,color:#000
    style PRESC fill:#FFEAA7,color:#000
    style SCORE fill:#DDA0DD,color:#000
    style REPORT fill:#98D8C8,color:#000
    style LLM fill:#F7DC6F,color:#000
    style PRGEN fill:#F7DC6F,color:#000
```

---

## 4. ディレクトリ構成

```
reprodoctor/
├── cmd/
│   └── reprodoctor/
│       └── main.go                 # エントリポイント
├── internal/
│   ├── cli/
│   │   ├── root.go                 # ルートコマンド
│   │   ├── run.go                  # run サブコマンド
│   │   ├── diff.go                 # diff サブコマンド
│   │   ├── badge.go                # badge サブコマンド
│   │   ├── fix.go                  # fix サブコマンド
│   │   └── report.go               # report サブコマンド
│   ├── build/
│   │   ├── engine.go               # Build Engine
│   │   ├── buildkit.go             # BuildKit実装
│   │   └── snapshot.go             # ビルドスナップショット
│   ├── diff/
│   │   ├── engine.go               # Diff Engine
│   │   ├── diffoci.go              # diffoci アダプタ
│   │   └── types.go                # 差分データ型
│   ├── classify/
│   │   ├── engine.go               # Classifier Engine
│   │   ├── rules.go                # ルールローダー
│   │   └── categories.go           # カテゴリ定義
│   ├── prescribe/
│   │   ├── engine.go               # Prescription Engine
│   │   └── db.go                   # 処方箋DBアクセス
│   ├── score/
│   │   ├── engine.go               # Scoring Engine
│   │   └── badge.go                # バッジ生成
│   ├── report/
│   │   ├── engine.go               # Report Engine
│   │   ├── markdown.go             # Markdown生成
│   │   ├── html.go                 # HTML生成
│   │   └── json.go                 # JSON生成
│   ├── llm/
│   │   ├── engine.go               # LLM Engine
│   │   ├── summarize.go            # 差分要約
│   │   └── prgen.go                # PR文面生成
│   └── orchestrator/
│       └── run.go                  # 実行オーケストレータ
├── data/
│   ├── rules/                      # 分類ルール (YAML)
│   │   ├── timestamp.yaml
│   │   ├── package.yaml
│   │   ├── archive.yaml
│   │   ├── ordering.yaml
│   │   ├── network.yaml
│   │   └── environment.yaml
│   ├── prescriptions/              # 処方箋 DB (YAML)
│   │   ├── timestamp.yaml
│   │   ├── package.yaml
│   │   ├── archive.yaml
│   │   ├── ordering.yaml
│   │   ├── network.yaml
│   │   └── environment.yaml
│   └── templates/                  # レポートテンプレート
│       ├── report.md.tmpl
│       ├── report.html.tmpl
│       └── badge.svg.tmpl
├── action/                         # GitHub Action
│   ├── action.yml
│   └── entrypoint.sh
├── examples/                       # サンプルDockerfile
│   ├── python/
│   ├── node/
│   └── go/
├── go.mod
├── go.sum
├── Makefile
├── Dockerfile                      # reprodoctor自体のDockerfile
└── README.md
```

---

## 5. 外部依存関係

```mermaid
graph LR
    RD["reprodoctor"]

    RD --> |"ビルド実行"| BK["BuildKit / buildx"]
    RD --> |"差分比較"| DI["diffoci"]
    RD --> |"コンテナ操作"| DK["Docker Engine"]
    RD --> |"CLI フレームワーク"| CB["cobra"]
    RD --> |"テンプレート"| GT["Go html/template"]
    RD -.-> |"LLM API"| OAI["OpenAI API"]
    RD -.-> |"PR 作成"| GH["GitHub API<br/>(go-github)"]

    style BK fill:#2496ED,color:#fff
    style DI fill:#326CE5,color:#fff
    style DK fill:#2496ED,color:#fff
    style CB fill:#00ADD8,color:#fff
    style OAI fill:#74AA9C,color:#fff
    style GH fill:#333,color:#fff
```

| 依存          | バージョン | 必須/任意 | 用途                   |
| ------------- | ---------- | --------- | ---------------------- |
| Docker Engine | 20.10+     | 必須      | コンテナビルド・管理   |
| BuildKit      | 0.12+      | 推奨      | 再現ビルド対応ビルダー |
| diffoci       | 0.1+       | 必須      | OCI イメージ差分比較   |
| cobra         | v1.8+      | 必須      | CLIフレームワーク      |
| go-github     | v60+       | 任意      | GitHub API連携         |
| OpenAI Go SDK | latest     | 任意      | LLM連携                |

---

## 6. エラーハンドリング方針

```mermaid
flowchart TD
    ERR["エラー発生"] --> TYPE{"エラー種別"}

    TYPE --> |"Docker未起動"| PREREQ["前提条件エラー"]
    TYPE --> |"diffoci未インストール"| PREREQ
    TYPE --> |"ビルド失敗"| BUILD_ERR["ビルドエラー"]
    TYPE --> |"diffoci実行失敗"| DIFF_ERR["差分比較エラー"]
    TYPE --> |"LLM API失敗"| LLM_ERR["LLMエラー"]
    TYPE --> |"分類不能"| CLASS_ERR["分類エラー"]

    PREREQ --> |"明確なメッセージ +<br/>インストール手順"| EXIT1["exit 1"]
    BUILD_ERR --> |"ビルドログ表示 +<br/>一般的な対処法"| EXIT2["exit 2"]
    DIFF_ERR --> |"raw diff出力 +<br/>diffociバグ報告先"| EXIT3["exit 3"]
    LLM_ERR --> |"LLMスキップして<br/>ルールベースのみで継続"| CONTINUE["処理続行"]
    CLASS_ERR --> |"UNKカテゴリに<br/>フォールバック"| CONTINUE
```

**原則:**

- LLMはベストエフォート。失敗時はルールベースのみで完結する
- 前提条件エラーは明確なメッセージとインストール手順を表示
- 分類不能な差分は `UNK` として報告し、処理を停止しない
