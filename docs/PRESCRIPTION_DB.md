# ReproDocker Doctor — 処方箋DB設計書

**Version:** 1.0.0-draft
**Date:** 2026-03-29

---

## 1. 処方箋DB概要

処方箋DB（Prescription Database）は、差分カテゴリに対応する修正案を構造化して格納するデータベースである。YAMLファイルとして管理され、組込みDB + ユーザー拡張の2層構造を持つ。

```mermaid
flowchart TD
    subgraph "処方箋DB"
        BUILTIN["組込み処方箋<br/>(data/prescriptions/)"]
        CUSTOM["ユーザー処方箋<br/>(~/.reprodoctor/prescriptions/)"]
    end

    CLASS["ClassificationResult"] --> MATCH["マッチングエンジン"]
    BUILTIN --> MATCH
    CUSTOM --> MATCH

    MATCH --> RANK["優先度ソート"]
    RANK --> OUTPUT["PrescriptionList"]

    OUTPUT --> REPORT["レポート組込み"]
    OUTPUT --> FIX["Dockerfile修正案"]
    OUTPUT --> PR["PR文面生成"]
```

---

## 2. 処方箋YAMLスキーマ

```yaml
# 処方箋ファイルのスキーマ定義
prescription:
    id: string # 一意識別子 (例: "RX-TS-001")
    category: string # 対応カテゴリ (TS, PKG, ARC, ORD, NET, ENV)
    title: string # 処方箋タイトル
    description: string # 詳細説明
    severity: string # low | medium | high
    impact: string # 適用による改善見込み

    applies_to: # 適用条件
        rule_ids: [] # マッチするルールID
        paths: [] # マッチするファイルパスパターン

    fix: # 修正内容
        type: string # dockerfile | buildkit | ci | env | config
        before: string # 修正前のコード例
        after: string # 修正後のコード例
        explanation: string # 修正の説明

    references: [] # 参考文献URL
    tags: [] # タグ
```

---

## 3. 処方箋一覧

### 3.1 TS（タイムスタンプ）カテゴリ

```mermaid
flowchart LR
    TS["TS カテゴリ"] --> RX1["RX-TS-001<br/>SOURCE_DATE_EPOCH"]
    TS --> RX2["RX-TS-002<br/>BuildKit repro policy"]
    TS --> RX3["RX-TS-003<br/>--clamp-mtime"]
    TS --> RX4["RX-TS-004<br/>PYTHONDONTWRITEBYTECODE"]
```

#### RX-TS-001: SOURCE_DATE_EPOCH設定

```yaml
id: "RX-TS-001"
category: "TS"
title: "SOURCE_DATE_EPOCH環境変数の設定"
description: |
    SOURCE_DATE_EPOCH はビルド時のタイムスタンプを固定するための
    標準的な環境変数。多くのビルドツールがこの値を尊重し、
    出力に含まれるタイムスタンプを固定する。
severity: "high"
impact: "タイムスタンプ差異の大部分(推定70-90%)を解消"

applies_to:
    rule_ids: ["TS-001", "TS-002", "TS-003", "TS-005"]

fix:
    type: "dockerfile"
    before: |
        FROM python:3.11-slim
        COPY . /app
        RUN pip install -r requirements.txt
    after: |
        FROM python:3.11-slim
        ARG SOURCE_DATE_EPOCH=0
        ENV SOURCE_DATE_EPOCH=${SOURCE_DATE_EPOCH}
        COPY . /app
        RUN pip install -r requirements.txt
    explanation: |
        SOURCE_DATE_EPOCH=0 はUnix epoch (1970-01-01T00:00:00Z) を使用し、
        ビルド出力のタイムスタンプを固定する。
        より正確には、ソースのコミット日時を使用することも可能:
        `docker build --build-arg SOURCE_DATE_EPOCH=$(git log -1 --format=%ct)`

references:
    - "https://reproducible-builds.org/specs/source-date-epoch/"
    - "https://github.com/moby/buildkit/blob/master/docs/build-repro.md"
tags: ["core", "timestamp", "standard"]
```

#### RX-TS-002: BuildKit repro policy file

```yaml
id: "RX-TS-002"
category: "TS"
title: "BuildKit再現性ポリシーファイルの使用"
description: |
    BuildKitのrepro policy fileを使用して、ビルド出力の
    タイムスタンプや環境情報を制御する。
severity: "high"
impact: "レイヤ・イメージタイムスタンプ差異を解消"

applies_to:
    rule_ids: ["TS-002", "TS-005"]

fix:
    type: "buildkit"
    before: |
        docker buildx build -t myapp .
    after: |
        # buildkit-repro.json:
        # {
        #   "source-date-epoch": {
        #     "strategy": "clamp"
        #   }
        # }
        docker buildx build \
          --attest type=provenance,mode=max \
          --source-date-epoch=$(git log -1 --format=%ct) \
          -t myapp .
    explanation: |
        BuildKit v0.12+では --source-date-epoch オプションでレイヤの
        タイムスタンプをクランプできる。provenance attestation と
        組み合わせることでSLSA要件にも対応可能。

references:
    - "https://github.com/moby/buildkit/blob/master/docs/build-repro.md"
    - "https://docs.docker.com/build/attestations/"
tags: ["buildkit", "timestamp", "advanced"]
```

#### RX-TS-003: mtimeクランプ

```yaml
id: "RX-TS-003"
category: "TS"
title: "tarアーカイブのmtimeクランプ"
description: |
    tarアーカイブ作成時に--clamp-mtimeオプションを使用して
    タイムスタンプを固定する。
severity: "medium"
impact: "tarアーカイブのタイムスタンプ差異を解消"

applies_to:
    rule_ids: ["TS-001"]
    paths: ["*.tar", "*.tar.gz", "*.tgz"]

fix:
    type: "dockerfile"
    before: |
        RUN tar czf archive.tar.gz /data
    after: |
        RUN tar czf archive.tar.gz \
          --sort=name \
          --mtime="@${SOURCE_DATE_EPOCH:-0}" \
          --clamp-mtime \
          /data
    explanation: |
        --sort=name でエントリを名前順にソートし、
        --mtime と --clamp-mtime でタイムスタンプをクランプする。

references:
    - "https://reproducible-builds.org/docs/archives/"
tags: ["archive", "timestamp"]
```

#### RX-TS-004: Python .pyc無効化

```yaml
id: "RX-TS-004"
category: "TS"
title: "Pythonバイトコード生成の制御"
description: |
    .pycファイルにはコンパイル日時が含まれるため、
    これを無効化するか、SOURCE_DATE_EPOCHで制御する。
severity: "low"
impact: "__pycache__配下のタイムスタンプ差異を解消"

applies_to:
    rule_ids: ["TS-004"]
    paths: ["**/__pycache__/**", "**/*.pyc"]

fix:
    type: "dockerfile"
    before: |
        FROM python:3.11-slim
        COPY . /app
        RUN python -c "import compileall; compileall.compile_dir('/app')"
    after: |
        FROM python:3.11-slim
        ENV PYTHONDONTWRITEBYTECODE=1
        COPY . /app
        # もしくは SOURCE_DATE_EPOCH を設定して .pyc のタイムスタンプを固定
    explanation: |
        PYTHONDONTWRITEBYTECODE=1 で.pycファイル生成を停止するか、
        SOURCE_DATE_EPOCH 設定で.pyc内のタイムスタンプを固定する。

references:
    - "https://docs.python.org/3/using/cmdline.html#envvar-PYTHONDONTWRITEBYTECODE"
tags: ["python", "timestamp"]
```

---

### 3.2 PKG（パッケージ解決）カテゴリ

```mermaid
flowchart LR
    PKG["PKG カテゴリ"] --> RX5["RX-PKG-001<br/>aptバージョンピン"]
    PKG --> RX6["RX-PKG-002<br/>pip lockfile"]
    PKG --> RX7["RX-PKG-003<br/>npm lockfile"]
    PKG --> RX8["RX-PKG-004<br/>Go vendor"]
    PKG --> RX9["RX-PKG-005<br/>aptスナップショット"]
```

#### RX-PKG-001: apt パッケージバージョンピン留め

```yaml
id: "RX-PKG-001"
category: "PKG"
title: "aptパッケージのバージョンピン留め"
description: |
    apt-getで正確なバージョンを指定してインストールする。
    バージョンはapt-cacheで確認可能。
severity: "high"
impact: "aptパッケージのバージョン浮動を完全に排除"

applies_to:
    rule_ids: ["PKG-001"]

fix:
    type: "dockerfile"
    before: |
        RUN apt-get update && apt-get install -y \
          curl \
          libssl3
    after: |
        RUN apt-get update && apt-get install -y \
          curl=7.88.1-10+deb12u5 \
          libssl3=3.0.13-1~deb12u1
    explanation: |
        パッケージ名=バージョン で固定する。
        利用可能なバージョンは `apt-cache policy <package>` で確認可能。
        注意: ベースイメージのアップデートでバージョンが利用不能になる場合がある。

references:
    - "https://reproducible-builds.org/docs/package-managers/"
tags: ["apt", "pinning", "core"]
```

#### RX-PKG-002: pip requirements.txt + ハッシュ

```yaml
id: "RX-PKG-002"
category: "PKG"
title: "pip依存のバージョン固定とハッシュ検証"
description: |
    pip-compile等でバージョンをロックし、ハッシュ検証を有効にする。
severity: "high"
impact: "pipパッケージのバージョン浮動とサプライチェーン攻撃リスクを排除"

applies_to:
    rule_ids: ["PKG-002"]

fix:
    type: "dockerfile"
    before: |
        COPY requirements.txt .
        RUN pip install -r requirements.txt
    after: |
        # pip-compile --generate-hashes で生成
        COPY requirements.txt .
        RUN pip install \
          --require-hashes \
          --no-deps \
          -r requirements.txt
    explanation: |
        pip-compile (pip-tools) でバージョンとハッシュを固定した
        requirements.txt を生成し、--require-hashes で検証する。
        --no-deps で依存の自動解決を無効にし、完全にlockfileに従う。

references:
    - "https://pip.pypa.io/en/stable/topics/secure-installs/"
    - "https://github.com/jazzband/pip-tools"
tags: ["pip", "python", "pinning", "hash"]
```

#### RX-PKG-003: npm ci + package-lock.json

```yaml
id: "RX-PKG-003"
category: "PKG"
title: "npm ciとpackage-lock.jsonの活用"
description: |
    npm install の代わりに npm ci を使用し、lockfileに完全に従う。
severity: "high"
impact: "npmパッケージの非決定的解決を排除"

applies_to:
    rule_ids: ["PKG-003"]

fix:
    type: "dockerfile"
    before: |
        COPY package.json .
        RUN npm install
    after: |
        COPY package.json package-lock.json .
        RUN npm ci --ignore-scripts
    explanation: |
        npm ci は package-lock.json に完全に従い、決定的なインストールを行う。
        --ignore-scripts でpostinstallスクリプト等の非決定的処理を無効化。
        package-lock.json も含めてCOPYすること。

references:
    - "https://docs.npmjs.com/cli/v10/commands/npm-ci"
tags: ["npm", "node", "pinning"]
```

#### RX-PKG-004: Go modules vendor

```yaml
id: "RX-PKG-004"
category: "PKG"
title: "Go modulesのvendoring"
description: |
    go mod vendor で依存をリポジトリに含め、ネットワーク依存を排除する。
severity: "medium"
impact: "Go依存のネットワーク由来差異を排除"

applies_to:
    rule_ids: ["PKG-004"]

fix:
    type: "dockerfile"
    before: |
        COPY go.mod go.sum .
        RUN go mod download
        COPY . .
        RUN go build -o /app
    after: |
        COPY go.mod go.sum .
        COPY vendor/ vendor/
        COPY . .
        RUN go build -mod=vendor -o /app
    explanation: |
        ローカルで `go mod vendor` を実行し、vendor/ をリポジトリにコミット。
        ビルド時は -mod=vendor でvendorディレクトリのみを使用する。

references:
    - "https://go.dev/ref/mod#go-mod-vendor"
tags: ["go", "vendor", "pinning"]
```

#### RX-PKG-005: Debian Snapshotリポジトリ

```yaml
id: "RX-PKG-005"
category: "PKG"
title: "Debian Snapshotリポジトリの使用"
description: |
    snapshot.debian.org を使用して特定時点のパッケージリポジトリに
    固定する。バージョンピン留めよりも包括的な解決策。
severity: "medium"
impact: "aptパッケージの完全な時点固定"

applies_to:
    rule_ids: ["PKG-001"]

fix:
    type: "dockerfile"
    before: |
        FROM debian:bookworm-slim
        RUN apt-get update && apt-get install -y curl
    after: |
        FROM debian:bookworm-slim
        ARG SNAPSHOT_DATE=20260301
        RUN echo "deb [check-valid-until=no] \
          http://snapshot.debian.org/archive/debian/${SNAPSHOT_DATE}T000000Z \
          bookworm main" > /etc/apt/sources.list && \
          apt-get update && apt-get install -y curl
    explanation: |
        Debian Snapshot アーカイブの特定日時に固定することで、
        個別バージョン指定なしにリポジトリ全体を再現可能にする。

references:
    - "https://snapshot.debian.org/"
    - "https://wiki.debian.org/DebianRepository/Snapshots"
tags: ["apt", "debian", "snapshot", "advanced"]
```

---

### 3.3 ARC（アーカイブメタデータ）カテゴリ

```mermaid
flowchart LR
    ARC["ARC カテゴリ"] --> RX10["RX-ARC-001<br/>tar --sort --mtime"]
    ARC --> RX11["RX-ARC-002<br/>gzip -n"]
    ARC --> RX12["RX-ARC-003<br/>strip-nondeterminism"]
```

#### RX-ARC-001: tarの決定的オプション

```yaml
id: "RX-ARC-001"
category: "ARC"
title: "tarアーカイブの決定的作成"
description: |
    tar アーカイブ作成時に非決定的要素を排除するオプションを使用する。
severity: "medium"
impact: "tarアーカイブの非再現性を完全に排除"

fix:
    type: "dockerfile"
    before: |
        RUN tar czf output.tar.gz /data
    after: |
        RUN tar czf output.tar.gz \
          --sort=name \
          --mtime="@${SOURCE_DATE_EPOCH:-0}" \
          --clamp-mtime \
          --owner=0 --group=0 --numeric-owner \
          /data
    explanation: |
        --sort=name: エントリをアルファベット順にソート
        --mtime + --clamp-mtime: タイムスタンプを固定
        --owner=0 --group=0: オーナー情報を固定
        --numeric-owner: 名前解決を無効化

references:
    - "https://reproducible-builds.org/docs/archives/"
tags: ["tar", "archive"]
```

#### RX-ARC-002: gzip非決定的ヘッダの排除

```yaml
id: "RX-ARC-002"
category: "ARC"
title: "gzip圧縮の非決定的ヘッダ排除"
description: |
    gzip -n オプションでタイムスタンプとファイル名をヘッダに含めない。
severity: "low"
impact: "gzipヘッダのOS/タイムスタンプ差異を排除"

fix:
    type: "dockerfile"
    before: |
        RUN gzip output.log
    after: |
        RUN gzip -n output.log
    explanation: |
        -n オプションでオリジナルファイル名とタイムスタンプを
        ヘッダに含めないようにする。

references:
    - "https://reproducible-builds.org/docs/archives/"
tags: ["gzip", "archive"]
```

---

### 3.4 ORD（順序差異）カテゴリ

#### RX-ORD-001: ファイルリストのソート

```yaml
id: "RX-ORD-001"
category: "ORD"
title: "ファイルリストの決定的ソート"
description: |
    find/glob等で取得するファイルリストをLC_ALL=Cでソートする。
severity: "low"
impact: "ファイルリスト順序の非決定性を排除"

fix:
    type: "dockerfile"
    before: |
        RUN find /data -name "*.txt" -exec cat {} + > combined.txt
    after: |
        RUN find /data -name "*.txt" | LC_ALL=C sort | xargs cat > combined.txt
    explanation: |
        LC_ALL=C を指定してソートすることで、ロケールに依存しない
        決定的な順序を保証する。

references:
    - "https://reproducible-builds.org/docs/stable-inputs/"
tags: ["sort", "ordering"]
```

---

### 3.5 NET（ネットワーク由来）カテゴリ

#### RX-NET-001: ダウンロードファイルのハッシュ検証

```yaml
id: "RX-NET-001"
category: "NET"
title: "ダウンロードファイルのハッシュ検証"
description: |
    curl/wget等で取得するファイルにハッシュ検証を追加する。
severity: "high"
impact: "ダウンロードファイルの内容変化を即座に検出"

fix:
    type: "dockerfile"
    before: |
        RUN curl -fsSL https://example.com/tool.tar.gz | tar xz
    after: |
        ARG TOOL_SHA256=abc123...
        RUN curl -fsSL -o /tmp/tool.tar.gz https://example.com/tool.tar.gz && \
            echo "${TOOL_SHA256}  /tmp/tool.tar.gz" | sha256sum -c - && \
            tar xzf /tmp/tool.tar.gz -C /usr/local/bin/
    explanation: |
        ダウンロードしたファイルのSHA-256ハッシュを検証し、
        内容が変化した場合はビルドを失敗させる。

references:
    - "https://reproducible-builds.org/docs/source-download/"
tags: ["download", "hash", "security"]
```

---

### 3.6 ENV（環境依存）カテゴリ

#### RX-ENV-001: マルチステージビルドによる環境情報の排除

```yaml
id: "RX-ENV-001"
category: "ENV"
title: "マルチステージビルドによる環境情報排除"
description: |
    マルチステージビルドで最終イメージにビルド環境情報を持ち込まない。
severity: "medium"
impact: "ビルドホスト環境の漏洩を排除"

fix:
    type: "dockerfile"
    before: |
        FROM golang:1.22
        COPY . .
        RUN go build -o /app
        CMD ["/app"]
    after: |
        FROM golang:1.22 AS builder
        COPY . .
        RUN CGO_ENABLED=0 go build \
          -trimpath \
          -ldflags="-s -w -buildid=" \
          -o /app

        FROM scratch
        COPY --from=builder /app /app
        CMD ["/app"]
    explanation: |
        -trimpath: ビルドパス情報をバイナリから除去
        -ldflags="-s -w -buildid=": デバッグ情報とbuild IDを除去
        scratch ベースイメージでビルド環境を完全に分離

references:
    - "https://go.dev/doc/go1.13#go-command"
    - "https://reproducible-builds.org/docs/build-path/"
tags: ["multistage", "go", "environment"]
```

---

## 4. 処方箋影響度マッピング

```mermaid
flowchart TD
    subgraph "高インパクト (Quick Wins)"
        H1["RX-TS-001<br/>SOURCE_DATE_EPOCH<br/>推定改善: 15-30%"]
        H2["RX-TS-002<br/>BuildKit repro policy<br/>推定改善: 5-10%"]
        H3["RX-PKG-001<br/>aptバージョンピン<br/>推定改善: 5-15%"]
    end

    subgraph "中インパクト"
        M1["RX-PKG-002<br/>pip lockfile"]
        M2["RX-PKG-003<br/>npm ci"]
        M3["RX-ARC-001<br/>tar決定的オプション"]
        M4["RX-ENV-001<br/>マルチステージ"]
    end

    subgraph "低インパクト (細部改善)"
        L1["RX-TS-004<br/>PYTHONDONTWRITEBYTECODE"]
        L2["RX-ARC-002<br/>gzip -n"]
        L3["RX-ORD-001<br/>LC_ALL=C sort"]
    end

    H1 --> SCORE["Repro Score<br/>改善"]
    H2 --> SCORE
    H3 --> SCORE
    M1 --> SCORE
    M2 --> SCORE
    M3 --> SCORE
    M4 --> SCORE
    L1 --> SCORE
    L2 --> SCORE
    L3 --> SCORE
```

---

## 5. 処方箋適用の推奨順序

```mermaid
flowchart TD
    START["診断レポート受領"] --> Q1{"TS差異が<br/>支配的?"}

    Q1 -->|"Yes"| FIX1["RX-TS-001<br/>SOURCE_DATE_EPOCH"]
    FIX1 --> Q2{"PKG差異<br/>あり?"}

    Q1 -->|"No"| Q2

    Q2 -->|"Yes"| FIX2["該当パッケージマネージャ<br/>のピン留め処方箋"]
    FIX2 --> Q3{"ARC/ORD<br/>差異あり?"}

    Q2 -->|"No"| Q3

    Q3 -->|"Yes"| FIX3["tar/gzip/sort<br/>オプション処方箋"]
    FIX3 --> Q4{"NET差異<br/>あり?"}

    Q3 -->|"No"| Q4

    Q4 -->|"Yes"| FIX4["ハッシュ検証<br/>vendoring"]
    FIX4 --> Q5{"ENV差異<br/>あり?"}

    Q4 -->|"No"| Q5

    Q5 -->|"Yes"| FIX5["マルチステージ<br/>-trimpath等"]
    Q5 -->|"No"| DONE["再診断実行"]
    FIX5 --> DONE

    DONE --> CHECK{"Score >= 90?"}
    CHECK -->|"Yes"| SUCCESS["🎉 再現性達成"]
    CHECK -->|"No"| ITERATE["残存差異の<br/>個別対応"]
```

---

## 6. 処方箋DBの拡張方法

### 6.1 ユーザー定義処方箋の追加

```bash
# ユーザーカスタム処方箋ディレクトリ
mkdir -p ~/.reprodoctor/prescriptions/

# カスタム処方箋を追加
cat > ~/.reprodoctor/prescriptions/my-custom.yaml << 'EOF'
id: "RX-CUSTOM-001"
category: "PKG"
title: "社内パッケージリポジトリのピン留め"
description: "社内Artifactoryのバージョンを固定する"
severity: "high"
impact: "社内パッケージのバージョン浮動を排除"

applies_to:
  paths: ["/app/internal-packages/**"]

fix:
  type: "dockerfile"
  before: |
    RUN pip install --index-url https://artifactory.corp.example.com/simple/ internal-lib
  after: |
    RUN pip install --index-url https://artifactory.corp.example.com/simple/ internal-lib==2.3.1

references:
  - "https://wiki.corp.example.com/reproducible-builds"
tags: ["internal", "pip"]
EOF
```

### 6.2 処方箋の無効化

```yaml
# reprodoctor.yaml
prescribe:
    disabled_prescriptions:
        - "RX-TS-004" # PYTHONDONTWRITEBYTECODEは使わない
        - "RX-PKG-005" # Snapshotリポジトリは使わない
```
