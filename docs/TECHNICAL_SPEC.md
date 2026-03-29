# ReproDocker Doctor — 技術仕様書

**Version:** 1.0.0-draft
**Date:** 2026-03-29

---

## 1. 技術スタック

| レイヤ               | 技術                              | 選定理由                                                                    |
| -------------------- | --------------------------------- | --------------------------------------------------------------------------- |
| 言語                 | Go 1.22+                          | diffoci(Go製)との相性、シングルバイナリ配布、コンテナエコシステムとの親和性 |
| CLIフレームワーク    | cobra + viper                     | Go CLIデファクト、サブコマンド・設定ファイル対応                            |
| テンプレートエンジン | `text/template` / `html/template` | 標準ライブラリ、外部依存なし                                                |
| 差分比較             | diffoci                           | Go製OCI差分ツール、ライブラリとしても利用可能                               |
| ビルド実行           | docker buildx CLI                 | BuildKit経由の再現ビルド対応                                                |
| LLM連携              | OpenAI Go SDK                     | GPT-4oベース、プロバイダ差し替え可能なインターフェース                      |
| GitHub連携           | go-github v60                     | GitHub API操作                                                              |
| テスト               | `testing` + testify               | 標準 + アサーション                                                         |
| CI                   | GitHub Actions                    | OSSスタンダード                                                             |
| リリース             | GoReleaser                        | マルチプラットフォームバイナリ + Homebrew                                   |

---

## 2. 主要データ型定義

### 2.1 ビルド関連

```go
// BuildRequest はビルド実行のリクエスト
type BuildRequest struct {
    Dockerfile   string            // Dockerfileパス
    Context      string            // ビルドコンテキストパス
    BuildArgs    map[string]string // ビルド引数
    Builder      string            // ビルダー名 (buildkit, docker)
    Platform     string            // ターゲットプラットフォーム
    NoCache      bool              // キャッシュ無効化（デフォルトtrue）
    Delay        time.Duration     // 2回目ビルドまでの待機
}

// BuildResult はビルド結果
type BuildResult struct {
    ImageRef1    string            // 1回目のイメージ参照
    ImageRef2    string            // 2回目のイメージ参照
    Snapshot     BuildSnapshot     // ビルド環境スナップショット
    BuildLog1    string            // 1回目のビルドログ
    BuildLog2    string            // 2回目のビルドログ
    Duration1    time.Duration     // 1回目のビルド時間
    Duration2    time.Duration     // 2回目のビルド時間
}

// BuildSnapshot はビルド時の環境情報
type BuildSnapshot struct {
    DockerVersion   string
    BuildKitVersion string
    Platform        string
    BuildArgs       map[string]string
    EnvVars         map[string]string // 再現性関連のみ
    SourceDateEpoch string           // SOURCE_DATE_EPOCH値
    ReproPolicy     string           // BuildKit repro policy
    Timestamp       time.Time
}
```

### 2.2 差分関連

```go
// StructuredDiff は構造化された差分データ
type StructuredDiff struct {
    ImageA      ImageInfo      `json:"image_a"`
    ImageB      ImageInfo      `json:"image_b"`
    IsIdentical bool           `json:"is_identical"`
    Layers      []LayerDiff    `json:"layers"`
    Files       []FileDiff     `json:"files"`
    Config      ConfigDiff     `json:"config"`
    Manifest    ManifestDiff   `json:"manifest"`
    Summary     DiffSummary    `json:"summary"`
}

// ImageInfo はイメージのメタデータ
type ImageInfo struct {
    Ref        string `json:"ref"`
    Digest     string `json:"digest"`
    Size       int64  `json:"size"`
    Created    string `json:"created"`
    LayerCount int    `json:"layer_count"`
}

// LayerDiff はレイヤ間の差分
type LayerDiff struct {
    Index      int        `json:"index"`
    DigestA    string     `json:"digest_a"`
    DigestB    string     `json:"digest_b"`
    SizeA      int64      `json:"size_a"`
    SizeB      int64      `json:"size_b"`
    IsIdentical bool      `json:"is_identical"`
    Files      []FileDiff `json:"files"`
}

// FileDiff はファイル単位の差分
type FileDiff struct {
    Path       string `json:"path"`
    ChangeType string `json:"change_type"` // added, removed, modified
    SizeA      int64  `json:"size_a"`
    SizeB      int64  `json:"size_b"`
    MtimeA     string `json:"mtime_a,omitempty"`
    MtimeB     string `json:"mtime_b,omitempty"`
    HashA      string `json:"hash_a,omitempty"`
    HashB      string `json:"hash_b,omitempty"`
    ModeA      string `json:"mode_a,omitempty"`
    ModeB      string `json:"mode_b,omitempty"`
    OwnerA     string `json:"owner_a,omitempty"`
    OwnerB     string `json:"owner_b,omitempty"`
    LayerIndex int    `json:"layer_index"`
}

// DiffSummary は差分の概要
type DiffSummary struct {
    TotalFiles     int   `json:"total_files"`
    IdenticalFiles int   `json:"identical_files"`
    ModifiedFiles  int   `json:"modified_files"`
    AddedFiles     int   `json:"added_files"`
    RemovedFiles   int   `json:"removed_files"`
    TotalBytes     int64 `json:"total_bytes"`
    DiffBytes      int64 `json:"diff_bytes"`
}
```

### 2.3 分類関連

```go
// ClassificationResult は分類結果
type ClassificationResult struct {
    Categories  map[Category][]ClassifiedDiff `json:"categories"`
    Summary     ClassificationSummary          `json:"summary"`
    UnknownRate float64                        `json:"unknown_rate"`
}

// Category は差分のカテゴリ
type Category string

const (
    CategoryTimestamp  Category = "TS"
    CategoryPackage    Category = "PKG"
    CategoryArchive    Category = "ARC"
    CategoryOrdering   Category = "ORD"
    CategoryNetwork    Category = "NET"
    CategoryEnvironment Category = "ENV"
    CategoryUnknown    Category = "UNK"
)

// ClassifiedDiff は分類済み差分
type ClassifiedDiff struct {
    File       FileDiff `json:"file"`
    Category   Category `json:"category"`
    RuleID     string   `json:"rule_id"`
    RuleName   string   `json:"rule_name"`
    Confidence float64  `json:"confidence"` // 0.0-1.0
    Severity   string   `json:"severity"`   // low, medium, high
    Reason     string   `json:"reason"`     // 分類理由
}

// ClassificationSummary は分類の統計
type ClassificationSummary struct {
    TotalDiffs      int            `json:"total_diffs"`
    ByCategory      map[Category]int `json:"by_category"`
    BySeverity      map[string]int   `json:"by_severity"`
    TopCategory     Category       `json:"top_category"`
    ClassifiedRate  float64        `json:"classified_rate"` // UNK以外の割合
}
```

### 2.4 処方箋関連

```go
// Prescription は一つの修正提案
type Prescription struct {
    ID          string   `yaml:"id"          json:"id"`
    Category    Category `yaml:"category"    json:"category"`
    Title       string   `yaml:"title"       json:"title"`
    Description string   `yaml:"description" json:"description"`
    Severity    string   `yaml:"severity"    json:"severity"`
    Fix         Fix      `yaml:"fix"         json:"fix"`
    References  []string `yaml:"references"  json:"references"`
    Tags        []string `yaml:"tags"        json:"tags"`
}

// Fix は具体的な修正内容
type Fix struct {
    Type        string `yaml:"type"        json:"type"` // dockerfile, buildkit, ci, env
    Before      string `yaml:"before"      json:"before"`
    After       string `yaml:"after"       json:"after"`
    Explanation string `yaml:"explanation" json:"explanation"`
}

// PrescriptionList は処方箋のリスト
type PrescriptionList struct {
    Prescriptions []MatchedPrescription `json:"prescriptions"`
    TotalCount    int                    `json:"total_count"`
}

// MatchedPrescription は差分にマッチした処方箋
type MatchedPrescription struct {
    Prescription Prescription    `json:"prescription"`
    MatchedDiffs []ClassifiedDiff `json:"matched_diffs"`
    Impact       string          `json:"impact"` // 修正による改善見込み
}
```

### 2.5 スコア関連

```go
// ScoreResult は再現性スコアの結果
type ScoreResult struct {
    ReproScore      int                       `json:"repro_score"`       // 0-100
    Grade           string                    `json:"grade"`             // A-F
    Label           string                    `json:"label"`             // 人間向けラベル
    Color           string                    `json:"color"`             // バッジカラー
    CategoryImpact  map[Category]float64      `json:"category_impact"`   // カテゴリ別影響度
    MatchedBytes    int64                     `json:"matched_bytes"`
    TotalBytes      int64                     `json:"total_bytes"`
    BadgeSVG        string                    `json:"badge_svg,omitempty"`
}
```

---

## 3. エンジン間インターフェース

```mermaid
classDiagram
    class BuildEngine {
        <<interface>>
        +Build(req BuildRequest) (BuildResult, error)
        +Cleanup(result BuildResult) error
    }

    class DiffEngine {
        <<interface>>
        +Diff(image1 string, image2 string) (StructuredDiff, error)
    }

    class ClassifierEngine {
        <<interface>>
        +Classify(diff StructuredDiff) (ClassificationResult, error)
        +LoadRules(dir string) error
    }

    class PrescriptionEngine {
        <<interface>>
        +Prescribe(result ClassificationResult) (PrescriptionList, error)
        +LoadDB(dir string) error
    }

    class ScoringEngine {
        <<interface>>
        +Score(diff StructuredDiff, class ClassificationResult) (ScoreResult, error)
        +GenerateBadge(score ScoreResult) (string, error)
    }

    class ReportEngine {
        <<interface>>
        +Generate(ctx ReportContext) (Report, error)
    }

    class LLMEngine {
        <<interface>>
        +Summarize(ctx SummarizeContext) (string, error)
        +GeneratePRBody(ctx PRContext) (string, error)
    }

    class Orchestrator {
        -build BuildEngine
        -diff DiffEngine
        -classifier ClassifierEngine
        -prescriber PrescriptionEngine
        -scorer ScoringEngine
        -reporter ReportEngine
        -llm LLMEngine
        +Run(req RunRequest) (RunResult, error)
    }

    Orchestrator --> BuildEngine
    Orchestrator --> DiffEngine
    Orchestrator --> ClassifierEngine
    Orchestrator --> PrescriptionEngine
    Orchestrator --> ScoringEngine
    Orchestrator --> ReportEngine
    Orchestrator --> LLMEngine
```

---

## 4. 分類ルールエンジン仕様

### 4.1 ルール定義フォーマット (YAML)

```yaml
# data/rules/timestamp.yaml
rules:
    - id: "TS-001"
      name: "file_mtime_only"
      description: "ファイルの内容は同一だが、mtimeが異なる"
      category: "TS"
      severity: "low"
      confidence: 0.95
      match:
          type: "file"
          conditions:
              - field: "hash_a"
                op: "eq"
                ref: "hash_b"
              - field: "mtime_a"
                op: "neq"
                ref: "mtime_b"

    - id: "TS-002"
      name: "layer_created_timestamp"
      description: "レイヤの作成タイムスタンプが異なる"
      category: "TS"
      severity: "low"
      confidence: 0.99
      match:
          type: "layer"
          conditions:
              - field: "created_a"
                op: "neq"
                ref: "created_b"
```

### 4.2 ルール評価順序

```mermaid
flowchart TD
    START["差分エントリ"] --> LOAD["ルールファイル読込<br/>(優先度順)"]
    LOAD --> EVAL["ルール順次評価"]

    EVAL --> MATCH{"マッチ?"}
    MATCH -->|"Yes"| CONF{"既存分類より<br/>confidence高い?"}
    CONF -->|"Yes"| ASSIGN["カテゴリ割当"]
    CONF -->|"No"| NEXT["次のルールへ"]
    MATCH -->|"No"| NEXT

    NEXT --> MORE{"残りルール<br/>あり?"}
    MORE -->|"Yes"| EVAL
    MORE -->|"No"| UNCAT{"分類済み?"}
    UNCAT -->|"No"| UNK["UNK割当"]
    UNCAT -->|"Yes"| DONE["完了"]
    UNK --> DONE
    ASSIGN --> DONE
```

ルール評価は **高confidence順** に行い、最初にマッチした高confidenceルールを優先する。

---

## 5. diffoci 統合仕様

### 5.1 呼び出しインターフェース

```go
// DiffociAdapter は diffoci CLI をラップするアダプタ
type DiffociAdapter struct {
    binaryPath string
    timeout    time.Duration
}

// Diff は2つのイメージの差分を取得
func (d *DiffociAdapter) Diff(image1, image2 string) (*StructuredDiff, error) {
    // diffoci diff --json <image1> <image2>
    // 出力をパースして StructuredDiff に変換
}
```

### 5.2 diffoci出力のマッピング

```mermaid
flowchart LR
    subgraph "diffoci output (JSON)"
        D1["manifests diff"]
        D2["configs diff"]
        D3["layers diff"]
        D4["file entries diff"]
    end

    subgraph "StructuredDiff"
        S1["ManifestDiff"]
        S2["ConfigDiff"]
        S3["[]LayerDiff"]
        S4["[]FileDiff"]
    end

    D1 --> S1
    D2 --> S2
    D3 --> S3
    D4 --> S4
```

---

## 6. LLM連携仕様

### 6.1 プロンプト設計

```mermaid
flowchart TD
    subgraph "System Prompt"
        SP["あなたはDockerイメージの再現性の専門家です。<br/>差分分析結果をもとに、原因と修正案を説明してください。"]
    end

    subgraph "User Prompt"
        UP1["分類結果JSON"]
        UP2["処方箋リスト"]
        UP3["Dockerfileの内容"]
    end

    subgraph "Output"
        OUT1["人間向け要約 (日本語/英語)"]
        OUT2["PR タイトル + 本文"]
        OUT3["修正後 Dockerfile (差分)"]
    end

    SP --> LLM["LLM (GPT-4o)"]
    UP1 --> LLM
    UP2 --> LLM
    UP3 --> LLM
    LLM --> OUT1
    LLM --> OUT2
    LLM --> OUT3
```

### 6.2 コスト管理

| 操作             | 推定トークン数            | 推定コスト (GPT-4o) |
| ---------------- | ------------------------- | ------------------- |
| 差分要約         | ~2,000 入力 + ~500 出力   | ~$0.01              |
| PR文面生成       | ~3,000 入力 + ~800 出力   | ~$0.02              |
| Dockerfile修正案 | ~2,000 入力 + ~1,000 出力 | ~$0.02              |

**1回の実行あたり最大 ~$0.05**（LLM全機能利用時）

### 6.3 フォールバック方針

```
LLM利用時:
  API成功 → LLM生成結果を使用
  API失敗 → ルールベースの結果のみを表示（エラーメッセージ付き）
  タイムアウト → 同上

LLM未設定時:
  ルールベースの結果のみで完結（LLMセクション省略）
```

---

## 7. 設定ファイル仕様

### 7.1 reprodoctor.yaml

```yaml
# reprodoctor.yaml — プロジェクトルートに配置
version: "1"

build:
    builder: "buildkit" # buildkit | docker
    dockerfile: "Dockerfile"
    context: "."
    no_cache: true
    delay: "0s" # 2回目ビルドまでの待機
    build_args:
        GO_VERSION: "1.22"
    platforms:
        - "linux/amd64"

diff:
    diffoci_path: "" # 空の場合はPATHから検索
    timeout: "300s"

classify:
    rules_dir: "" # 空の場合は組込ルールを使用
    custom_rules: [] # 追加カスタムルール

prescribe:
    db_dir: "" # 空の場合は組込DBを使用

score:
    threshold: 90 # CI失敗の閾値

report:
    format: "markdown" # markdown | html | json
    output: "" # 空の場合は stdout

llm:
    enabled: false
    provider: "openai" # openai | anthropic | local
    model: "gpt-4o"
    api_key_env: "OPENAI_API_KEY"
    timeout: "30s"

github:
    create_pr: false
    token_env: "GITHUB_TOKEN"
    labels:
        - "reprodoctor"
        - "reproducibility"
```

---

## 8. テスト戦略

```mermaid
flowchart TD
    subgraph "Unit Tests"
        UT1["分類ルール<br/>評価テスト"]
        UT2["処方箋マッチング<br/>テスト"]
        UT3["スコア計算<br/>テスト"]
        UT4["レポート生成<br/>テスト"]
    end

    subgraph "Integration Tests"
        IT1["diffoci アダプタ<br/>テスト"]
        IT2["BuildKit ビルド<br/>テスト"]
        IT3["End-to-End<br/>パイプライン"]
    end

    subgraph "Golden File Tests"
        GT1["既知の差分入力<br/>→ 期待されるレポート出力"]
    end

    subgraph "Fixture Images"
        FI1["timestamp-diff<br/>テスト用イメージ"]
        FI2["package-diff<br/>テスト用イメージ"]
        FI3["identical<br/>テスト用イメージ"]
    end

    FI1 --> IT3
    FI2 --> IT3
    FI3 --> IT3
```

| テスト種別  | 対象                                 | 実行環境               |
| ----------- | ------------------------------------ | ---------------------- |
| Unit        | ルール評価、スコア計算、テンプレート | `go test` (Docker不要) |
| Integration | diffoci連携、ビルド実行              | Docker必要             |
| Golden File | 入出力の回帰テスト                   | `go test` (Docker不要) |
| E2E         | フルパイプライン                     | Docker + BuildKit 必要 |

---

## 9. リリース・配布

```mermaid
flowchart LR
    TAG["git tag v0.1.0"] --> GR["GoReleaser"]
    GR --> BIN["バイナリ<br/>(linux/mac/win)"]
    GR --> BREW["Homebrew Formula"]
    GR --> DEB["Docker Image<br/>(ghcr.io)"]
    GR --> REL["GitHub Release"]

    REL --> ACTION["GitHub Action<br/>(Marketplace)"]
```

| 配布チャネル   | フォーマット                                           |
| -------------- | ------------------------------------------------------ |
| GitHub Release | バイナリ (tar.gz)                                      |
| Homebrew       | `brew install reprodoctor`                             |
| Docker         | `ghcr.io/reprodoctor/reprodoctor:latest`               |
| GitHub Action  | `reprodoctor/action@v1`                                |
| go install     | `go install github.com/reprodoctor/reprodoctor@latest` |
