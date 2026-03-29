# ReproDocker Doctor — ドキュメント一覧

> Dockerイメージの再現性を診断し、差分の原因分類から修正提案まで一気通貫で行うCLIツール

---

## ドキュメント構成

```mermaid
flowchart TD
    ROOT["📁 docs/"]

    ROOT --> PRD["📄 PRD.md<br/>プロダクト要求仕様書"]
    ROOT --> ARCH["📄 ARCHITECTURE.md<br/>アーキテクチャ設計書"]
    ROOT --> TECH["📄 TECHNICAL_SPEC.md<br/>技術仕様書"]
    ROOT --> CLI["📄 CLI_DESIGN.md<br/>CLIインターフェース設計書"]
    ROOT --> ROAD["📄 ROADMAP.md<br/>開発ロードマップ"]
    ROOT --> DIFF["📄 DIFF_CATEGORIES.md<br/>差分カテゴリ分類仕様書"]
    ROOT --> PRESC["📄 PRESCRIPTION_DB.md<br/>処方箋DB設計書"]

    PRD --- PRD_DESC["問題定義、ユーザーペルソナ、<br/>コア機能、MVP定義、KPI"]
    ARCH --- ARCH_DESC["システム構成図、コンポーネント、<br/>データフロー、ディレクトリ構成"]
    TECH --- TECH_DESC["データ型定義、インターフェース、<br/>LLM仕様、設定ファイル、テスト"]
    CLI --- CLI_DESC["コマンド体系、フラグ、<br/>出力フォーマット、GitHub Action"]
    ROAD --- ROAD_DESC["8週間MVP計画、<br/>週次詳細、長期フェーズ"]
    DIFF --- DIFF_DESC["7カテゴリの詳細定義、<br/>検出ルール、拡張方法"]
    PRESC --- PRESC_DESC["15+処方箋の定義、<br/>適用順序、ユーザー拡張"]
```

## 各ドキュメントの概要

| ドキュメント                             | 対象読者                    | 内容                                                                     |
| ---------------------------------------- | --------------------------- | ------------------------------------------------------------------------ |
| [PRD.md](PRD.md)                         | PM / ステークホルダー       | プロダクトの全体像、問題定義、ユーザーストーリー、MVP機能、KPI           |
| [ARCHITECTURE.md](ARCHITECTURE.md)       | テックリード / アーキテクト | システムアーキテクチャ、コンポーネント図、データフロー、ディレクトリ構成 |
| [TECHNICAL_SPEC.md](TECHNICAL_SPEC.md)   | 開発者                      | Go型定義、インターフェース設計、LLM連携仕様、設定ファイル、テスト戦略    |
| [CLI_DESIGN.md](CLI_DESIGN.md)           | 開発者 / ユーザー           | コマンド・フラグ一覧、出力フォーマット例、GitHub Action設定例            |
| [ROADMAP.md](ROADMAP.md)                 | PM / 開発チーム             | 8週間MVP計画（Ganttチャート）、週次詳細、長期ロードマップ                |
| [DIFF_CATEGORIES.md](DIFF_CATEGORIES.md) | 開発者 / コントリビューター | 7カテゴリ（TS/PKG/ARC/ORD/NET/ENV/UNK）の詳細仕様と検出ルール            |
| [PRESCRIPTION_DB.md](PRESCRIPTION_DB.md) | 開発者 / ユーザー           | 15+処方箋の定義、YAMLスキーマ、適用フロー、ユーザー拡張方法              |

## クイックスタート（読む順序）

1. **[PRD.md](PRD.md)** — まずプロダクトの全体像を理解
2. **[ARCHITECTURE.md](ARCHITECTURE.md)** — システム構成を把握
3. **[ROADMAP.md](ROADMAP.md)** — 開発計画を確認
4. **[TECHNICAL_SPEC.md](TECHNICAL_SPEC.md)** + **[CLI_DESIGN.md](CLI_DESIGN.md)** — 実装詳細
5. **[DIFF_CATEGORIES.md](DIFF_CATEGORIES.md)** + **[PRESCRIPTION_DB.md](PRESCRIPTION_DB.md)** — ドメイン知識
