# ReproDocker Doctor — 差分カテゴリ分類仕様書

**Version:** 1.0.0-draft
**Date:** 2026-03-29

---

## 1. カテゴリ体系

```mermaid
mindmap
  root((差分カテゴリ))
    TS タイムスタンプ
      ファイル mtime/ctime
      レイヤ作成日時
      ログタイムスタンプ
      __pycache__ タイムスタンプ
    PKG パッケージ解決
      apt-get バージョン浮動
      pip バージョン浮動
      npm バージョン浮動
      go mod ハッシュ差異
    ARC アーカイブメタデータ
      tar ヘッダ
      gzip ヘッダ OS情報
      zip タイムスタンプ
    ORD 順序差異
      ディレクトリエントリ順
      パッケージインストール順
      ファイルリスト順
    NET ネットワーク由来
      ダウンロードファイル内容変化
      GPGキー更新
      CA証明書更新
    ENV 環境依存
      ホスト名埋込
      ビルドパス埋込
      UID/GID差異
    UNK 未分類
      上記に該当しない差分
```

---

## 2. カテゴリ詳細定義

### 2.1 TS — タイムスタンプ差異

**概要:** ビルド実行時刻に依存する差分。最も頻出するカテゴリ。

```mermaid
flowchart TD
    TS["TS: タイムスタンプ差異"]

    TS --> TS1["TS-001: ファイルmtimeのみ差異<br/>内容は同一だがmtimeが異なる"]
    TS --> TS2["TS-002: レイヤ作成日時<br/>OCI config.history[].created"]
    TS --> TS3["TS-003: ログ/キャッシュのタイムスタンプ<br/>apt/pip/npmのログファイル"]
    TS --> TS4["TS-004: __pycache__ コンパイル日時<br/>.pyc内部のタイムスタンプ"]
    TS --> TS5["TS-005: イメージcreated日時<br/>OCI config.created"]
```

**検出ルール:**

| ルールID | 条件                                                   | Confidence | Severity |
| -------- | ------------------------------------------------------ | ---------- | -------- |
| TS-001   | `hash_a == hash_b && mtime_a != mtime_b`               | 0.95       | low      |
| TS-002   | `layer.created_a != layer.created_b`                   | 0.99       | low      |
| TS-003   | path が `/var/log/`, `/var/cache/` 配下 かつ mtime差異 | 0.90       | low      |
| TS-004   | path が `__pycache__/` 配下 `.pyc` ファイル            | 0.92       | low      |
| TS-005   | OCI config `created` フィールドが異なる                | 0.99       | low      |

**代表的なファイルパスパターン:**

```
/var/log/dpkg.log
/var/log/apt/*
/var/cache/apt/pkgcache.bin
**/__pycache__/*.pyc
/usr/lib/python*/**.pyc
```

---

### 2.2 PKG — パッケージ解決差異

**概要:** パッケージマネージャがビルドごとに異なるバージョンを解決する差分。

```mermaid
flowchart TD
    PKG["PKG: パッケージ解決差異"]

    PKG --> PKG1["PKG-001: aptパッケージバージョン浮動<br/>dpkg statusのバージョン差異"]
    PKG --> PKG2["PKG-002: pipパッケージバージョン浮動<br/>site-packages内のバージョン差異"]
    PKG --> PKG3["PKG-003: npmパッケージバージョン浮動<br/>node_modules内の差異"]
    PKG --> PKG4["PKG-004: Go modulesハッシュ差異<br/>go.sumの差異"]
    PKG --> PKG5["PKG-005: gem/bundlerバージョン浮動"]
```

**検出ルール:**

| ルールID | 条件                                                          | Confidence | Severity |
| -------- | ------------------------------------------------------------- | ---------- | -------- |
| PKG-001  | path が `/var/lib/dpkg/` 配下 かつ 内容差異                   | 0.90       | high     |
| PKG-002  | path が `site-packages/` 配下 かつ `.dist-info/METADATA` 差異 | 0.88       | high     |
| PKG-003  | path が `node_modules/` 配下 かつ `package.json` 差異         | 0.85       | high     |
| PKG-004  | path が `go.sum` または `vendor/` 配下                        | 0.87       | medium   |
| PKG-005  | path が `gems/` 配下 かつ バージョンパターンの差異            | 0.85       | high     |

**代表的なファイルパスパターン:**

```
/var/lib/dpkg/status
/var/lib/dpkg/info/*.list
/usr/lib/python*/site-packages/*/.dist-info/METADATA
/app/node_modules/**/package.json
/go/pkg/mod/**
```

---

### 2.3 ARC — アーカイブメタデータ差異

**概要:** tar/gzip/zip等のアーカイブフォーマットに埋め込まれるメタデータの差分。

```mermaid
flowchart TD
    ARC["ARC: アーカイブメタデータ差異"]

    ARC --> ARC1["ARC-001: tarヘッダのタイムスタンプ<br/>tar内エントリのmtime"]
    ARC --> ARC2["ARC-002: gzipヘッダのOS情報<br/>gzipヘッダのOS byte"]
    ARC --> ARC3["ARC-003: gzipヘッダのタイムスタンプ<br/>MTIME field"]
    ARC --> ARC4["ARC-004: zipエントリのタイムスタンプ"]
    ARC --> ARC5["ARC-005: wheelパッケージのRECORD<br/>pipのwheel内ハッシュ"]
```

**検出ルール:**

| ルールID | 条件                                            | Confidence | Severity |
| -------- | ----------------------------------------------- | ---------- | -------- |
| ARC-001  | `.tar`, `.tar.gz`, `.tgz` ファイルで内容差異    | 0.80       | medium   |
| ARC-002  | `.gz` ファイルで先頭10バイトのみ差異（OS byte） | 0.92       | low      |
| ARC-003  | `.gz` ファイルでMTIMEフィールド差異             | 0.90       | low      |
| ARC-004  | `.zip`, `.whl`, `.jar` ファイルで内容差異       | 0.78       | medium   |
| ARC-005  | `.whl` 内の `RECORD` ファイル差異               | 0.85       | low      |

---

### 2.4 ORD — 順序差異

**概要:** ファイル内容は同一だが、エントリの並び順が異なる差分。

```mermaid
flowchart TD
    ORD["ORD: 順序差異"]

    ORD --> ORD1["ORD-001: ディレクトリエントリ順<br/>ファイルシステムの非決定的順序"]
    ORD --> ORD2["ORD-002: パッケージインストール順<br/>apt/yum並列インストール"]
    ORD --> ORD3["ORD-003: ファイルリスト順<br/>find/glob結果の順序"]
    ORD --> ORD4["ORD-004: JSON/YAMLキー順<br/>シリアライズの非決定的順序"]
```

**検出ルール:**

| ルールID | 条件                                         | Confidence | Severity |
| -------- | -------------------------------------------- | ---------- | -------- |
| ORD-001  | 同一レイヤ内で同内容ファイルの順序のみ異なる | 0.75       | low      |
| ORD-002  | `/var/lib/dpkg/info/` のファイル順序差異     | 0.80       | low      |
| ORD-003  | テキストファイルでソートすると一致           | 0.70       | low      |
| ORD-004  | JSON/YAMLファイルでキーソートすると一致      | 0.82       | low      |

---

### 2.5 NET — ネットワーク由来差異

**概要:** ビルド中のネットワークアクセスにより、取得内容が変化した差分。

```mermaid
flowchart TD
    NET["NET: ネットワーク由来差異"]

    NET --> NET1["NET-001: ダウンロードファイル内容変化<br/>curlやwget取得物の差異"]
    NET --> NET2["NET-002: GPGキーリング更新<br/>apt-key由来のキー更新"]
    NET --> NET3["NET-003: CA証明書更新<br/>ca-certificates パッケージ"]
    NET --> NET4["NET-004: パッケージリポジトリメタデータ<br/>Packages.gz等の更新"]
```

**検出ルール:**

| ルールID | 条件                                        | Confidence | Severity |
| -------- | ------------------------------------------- | ---------- | -------- |
| NET-001  | Dockerfile内のcurl/wget URLのファイルが差異 | 0.70       | high     |
| NET-002  | `/etc/apt/trusted.gpg.d/` 配下の差異        | 0.85       | medium   |
| NET-003  | `/etc/ssl/certs/` 配下の差異                | 0.88       | medium   |
| NET-004  | `/var/lib/apt/lists/` 配下の差異            | 0.90       | medium   |

---

### 2.6 ENV — 環境依存差異

**概要:** ビルドホストの環境情報がイメージ内に漏れ込む差分。

```mermaid
flowchart TD
    ENV["ENV: 環境依存差異"]

    ENV --> ENV1["ENV-001: ホスト名埋込<br/>ビルドホスト名の埋込"]
    ENV --> ENV2["ENV-002: ビルドパス埋込<br/>WORKDIR等の絶対パス"]
    ENV --> ENV3["ENV-003: UID/GID差異<br/>ファイルオーナー差異"]
    ENV --> ENV4["ENV-004: ロケール依存<br/>LC_ALL等の差異"]
```

**検出ルール:**

| ルールID | 条件                                         | Confidence | Severity |
| -------- | -------------------------------------------- | ---------- | -------- |
| ENV-001  | ファイル内容にhostname パターン検出          | 0.60       | medium   |
| ENV-002  | ビルドパスが異なるファイルに埋め込まれている | 0.65       | medium   |
| ENV-003  | `owner_a != owner_b`                         | 0.90       | low      |
| ENV-004  | ロケール依存の出力差異                       | 0.55       | low      |

---

### 2.7 UNK — 未分類

どのルールにもマッチしなかった差分。Unknown率が高い場合はルールの拡充が必要。

**監視指標:**

- Unknown率 > 20%: ルール拡充の検討を推奨
- Unknown率 > 40%: 警告をレポートに表示

---

## 3. 分類優先度マトリクス

```mermaid
quadrantChart
    title 差分カテゴリの頻度 vs 修正容易性
    x-axis "発生頻度" --> "高"
    y-axis "修正容易性" --> "高"
    quadrant-1 "Quick Wins"
    quadrant-2 "要対応"
    quadrant-3 "低優先度"
    quadrant-4 "ハイインパクト"
    TS: [0.9, 0.85]
    PKG: [0.6, 0.5]
    ARC: [0.3, 0.7]
    ORD: [0.4, 0.8]
    NET: [0.3, 0.3]
    ENV: [0.2, 0.6]
```

| 優先度 | カテゴリ | 理由                                   |
| ------ | -------- | -------------------------------------- |
| 1      | TS       | 最も頻出、SOURCE_DATE_EPOCHで即解決    |
| 2      | PKG      | セキュリティ影響大、lockfileで解決可能 |
| 3      | ORD      | ソートで比較的容易に解決               |
| 4      | ARC      | tarオプションで解決可能                |
| 5      | NET      | vendoringが必要で工数大                |
| 6      | ENV      | ケースバイケースで対応                 |

---

## 4. ルール拡張ガイドライン

### 4.1 カスタムルールの追加

```yaml
# custom-rules/my-rule.yaml
rules:
    - id: "CUSTOM-001"
      name: "my_custom_pattern"
      description: "カスタム差分パターン"
      category: "PKG" # 既存カテゴリに分類
      severity: "medium"
      confidence: 0.80
      match:
          type: "file"
          conditions:
              - field: "path"
                op: "regex"
                value: "/my/custom/path/.*"
              - field: "hash_a"
                op: "neq"
                ref: "hash_b"
```

### 4.2 新カテゴリの追加

将来的に追加が見込まれるカテゴリ：

| カテゴリID | 名称       | 想定内容                 |
| ---------- | ---------- | ------------------------ |
| `RAND`     | ランダム性 | UUID, ランダムシード由来 |
| `PARA`     | 並列性     | 並列ビルドの実行順序依存 |
| `SIGN`     | 署名差異   | コード署名、GPG署名      |

```mermaid
flowchart TD
    CURRENT["現行カテゴリ<br/>(TS, PKG, ARC, ORD, NET, ENV, UNK)"]
    FUTURE["将来カテゴリ<br/>(RAND, PARA, SIGN)"]
    CUSTOM["ユーザー定義カテゴリ"]

    CURRENT --> MERGE["統合ルールエンジン"]
    FUTURE --> MERGE
    CUSTOM --> MERGE

    MERGE --> CLASSIFY["分類実行"]
```
