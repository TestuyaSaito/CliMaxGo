# CliMaxGo - System Architecture

## 1. High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    CliMaxGo TUI (Go)                        │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐       │
│  │  Home/   │ │  Coin    │ │  Trade   │ │Portfolio │       │
│  │  List    │ │  View    │ │  Panel   │ │  View    │       │
│  └────┬─────┘ └────┬─────┘ └────┬─────┘ └────┬─────┘       │
│       └─────────────┴─────────────┴────────────┘            │
│                         │                                   │
│  ┌──────────────────────┴──────────────────────┐            │
│  │              Core Services                   │            │
│  │  ┌─────────┐ ┌─────────┐ ┌────────────┐    │            │
│  │  │ Wallet  │ │ Market  │ │ Portfolio  │    │            │
│  │  │ Core    │ │ Gateway │ │ Engine     │    │            │
│  │  └────┬────┘ └────┬────┘ └─────┬──────┘    │            │
│  │       │           │            │           │            │
│  │  ┌────┴────┐ ┌────┴────┐ ┌─────┴──────┐    │            │
│  │  │Keystore │ │ Trade   │ │  Create    │    │            │
│  │  │(local)  │ │Executor │ │  Engine    │    │            │
│  │  └─────────┘ └─────────┘ └────────────┘    │            │
│  └─────────────────────────────────────────────┘            │
└──────────────────────┬──────────────────────────────────────┘
                       │
          ┌────────────┼────────────┐
          │            │            │
          ▼            ▼            ▼
   ┌────────────┐ ┌─────────┐ ┌──────────┐
   │ Solana RPC │ │Jupiter  │ │ Indexer  │
   │ (Helius)   │ │   API   │ │ Backend │
   └────────────┘ └─────────┘ └──────────┘
                                    │
                              ┌─────┴─────┐
                              │ Postgres  │
                              │ + Redis   │
                              └───────────┘
```

## 2. Component Details

### 2.1 TUI Layer

**기술 스택:** Go + Bubble Tea + Lip Gloss + asciigraph

```
cmd/climaxgo/         # 엔트리포인트
internal/
  tui/
    app.go            # Bubble Tea 메인 모델, 라우팅
    screens/
      home.go         # 코인 리스트 테이블
      coin.go         # 코인 상세 + ASCII 차트
      trade.go        # 매매 패널
      portfolio.go    # 포트폴리오 뷰
      create.go       # 토큰 생성 위저드 (v1)
      wallet.go       # 지갑 관리 화면
      chat.go         # 커뮤니티 채팅 (v2)
    components/
      table.go        # 정렬/필터 가능 테이블
      chart.go        # ASCII 스파크라인/차트
      gauge.go        # Graduate 게이지 바
      popup.go        # 알림/에러 팝업
      image.go        # iTerm2 이미지 표시 + ASCII fallback
    styles/
      theme.go        # DOS 스타일 컬러/테마
    keys.go           # 키바인딩 정의
```

**화면 전환 구조:**
```
[HOME/LIST] ←→ [COIN VIEW] ←→ [TRADE]
     ↕               ↕
[PORTFOLIO]     [IMAGE POPUP]
     ↕
[WALLET]
     ↕
[CREATE] (v1)
```

키보드 네비게이션:
- `Tab` / `Shift+Tab`: 화면 전환
- `↑↓`: 리스트 탐색
- `Enter`: 선택/진입
- `Esc`: 뒤로가기
- `b`: Buy, `s`: Sell (Coin View에서)
- `q`: 종료
- `/`: 검색

### 2.2 Wallet Core

```
internal/
  wallet/
    wallet.go         # 지갑 생성, import, export 인터페이스
    keystore.go       # 암호화/복호화 로직
    signer.go         # 트랜잭션 서명 (로컬 only)
    memory.go         # 메모리 제로화 유틸
```

**암호화 흐름:**
```
[User Password]
      │
      ▼
[Argon2id] ──→ [Encryption Key (32 bytes)]
      │                    │
      │                    ▼
      │         [XChaCha20-Poly1305]
      │                    │
      ▼                    ▼
[Salt (16B)]    [Encrypted Private Key]
[Nonce (24B)]
      │                    │
      └────────┬───────────┘
               ▼
    ~/.climaxgo/keystore.enc
```

**keystore.enc 파일 구조:**
```
[version: 1 byte]
[salt: 16 bytes]
[nonce: 24 bytes]
[encrypted_key: 32 + 16 bytes (key + auth tag)]
```

### 2.3 Market Gateway

```
internal/
  market/
    provider.go       # 시세 데이터 인터페이스
    helius.go         # Helius RPC 클라이언트
    websocket.go      # 실시간 가격 업데이트
    types.go          # Token, Price, Candle 타입
```

**데이터 소스:**
- **가격/토큰 정보**: Helius RPC + DAS API
- **실시간 업데이트**: Solana WebSocket subscription
- **스왑 견적**: Jupiter Quote API
- **캔들/차트 데이터**: Indexer Backend (또는 Birdeye API fallback)

### 2.4 Trade Executor

```
internal/
  trade/
    executor.go       # 매매 실행 메인 로직
    jupiter.go        # Jupiter swap 연동
    priority.go       # Priority fee 추정/선택
    confirm.go        # 트랜잭션 확인 대기
    receipt.go        # 체결 결과 파싱
```

**매매 실행 흐름:**
```
[Quote 요청 (Jupiter)]
      │
      ▼
[슬리피지/수수료/priority fee 계산]
      │
      ▼
[유저 확인 (Y/N)]
      │
      ▼
[트랜잭션 빌드]
      │
      ▼
[로컬 서명 (wallet.signer)]
      │
      ▼
[전송 (sendTransaction)]
      │
      ▼
[확인 대기 (confirmTransaction)]
      │
      ├── 성공 → 체결 결과 표시 + DB 기록
      └── 실패 → 팝업 알림 + 재시도 옵션
```

### 2.5 Portfolio Engine

```
internal/
  portfolio/
    portfolio.go      # 포트폴리오 집계
    pnl.go            # 실현/미실현 손익 계산
    history.go        # 체결 이력 관리
    curve.go          # 자산 곡선 데이터
```

**PnL 계산:**
- 평균단가: 가중평균 방식
- 미실현 PnL: (현재가 - 평균단가) × 보유량
- 실현 PnL: 매도 시 (매도가 - 평균단가) × 매도량
- Win Rate: 실현 PnL > 0인 거래 / 전체 거래

### 2.6 Create Engine (MVP v1)

```
internal/
  create/
    wizard.go         # 생성 위저드 흐름
    token.go          # SPL 토큰 생성
    metadata.go       # 메타데이터 업로드 (Metaplex)
    media.go          # 이미지/배너 업로드 (IPFS/Arweave)
```

### 2.7 Local Storage

```
internal/
  store/
    db.go             # SQLite 초기화/마이그레이션
    trades.go         # 체결 이력 CRUD
    portfolio.go      # 포트폴리오 스냅샷
    cache.go          # 캔들/시세 캐시
    watchlist.go      # 워치리스트 (v1)
```

**SQLite 테이블:**
```sql
-- 체결 이력
trades (
  id, token_address, side, amount, price_usd,
  fee_sol, priority_fee, tx_hash, status, created_at
)

-- 포트폴리오 스냅샷
portfolio_snapshots (
  id, total_value_usd, sol_balance, unrealized_pnl,
  realized_pnl, created_at
)

-- 캔들 캐시
candle_cache (
  token_address, interval, open, high, low, close,
  volume, timestamp
)

-- 토큰 이미지 캐시 경로
image_cache (
  token_address, coin_name, file_path, downloaded_at
)
```

### 2.8 Indexer Backend (주 7)

별도 서버. CLI가 직접 Solana RPC만으로 처리하기엔 느린 작업들을 담당.

```
backend/
  indexer/
    listener.go       # Solana 블록 리스너
    aggregator.go     # 캔들, 홀더, 볼륨 집계
    trending.go       # 트렌딩 랭킹 계산
  api/
    server.go         # REST API (Fiber/Echo)
    handlers.go       # 엔드포인트 핸들러
  store/
    postgres.go       # 메인 저장소
    redis.go          # 캐시/실시간 데이터
```

**API 엔드포인트:**
```
GET  /api/v1/tokens              # 토큰 리스트 (정렬/필터)
GET  /api/v1/tokens/:address     # 토큰 상세
GET  /api/v1/tokens/:address/candles  # 캔들 데이터
GET  /api/v1/tokens/:address/holders  # 홀더 정보
GET  /api/v1/trending            # 트렌딩
WS   /ws/prices                  # 실시간 가격
```

## 3. Directory Structure

```
climaxgo/
├── cmd/
│   └── climaxgo/
│       └── main.go              # 엔트리포인트
├── internal/
│   ├── tui/                     # TUI 레이어 (위 참조)
│   ├── wallet/                  # 지갑/키스토어
│   ├── market/                  # 시세 데이터
│   ├── trade/                   # 매매 실행
│   ├── portfolio/               # 포트폴리오/PnL
│   ├── create/                  # 토큰 생성 (v1)
│   ├── store/                   # SQLite 로컬 DB
│   └── config/                  # 설정 관리
├── backend/                     # 인덱서 백엔드 (주 7)
│   ├── indexer/
│   ├── api/
│   └── store/
├── pkg/
│   └── solana/                  # Solana 공통 유틸
├── configs/
│   └── default.yaml             # 기본 설정
├── PRD.md
├── ARCHITECTURE.md
├── ROADMAP.md
├── go.mod
├── go.sum
├── Makefile
└── .gitignore
```

## 4. Technology Stack

| Layer | Technology | Rationale |
|-------|------------|-----------|
| Language | Go 1.22+ | 크로스컴파일, 바이너리 배포, 성능 |
| TUI Framework | Bubble Tea | Go TUI 표준, Elm 아키텍처 |
| TUI Styling | Lip Gloss | Bubble Tea 공식 스타일링 |
| Charts | asciigraph / termui | ASCII 차트 렌더링 |
| Crypto | golang.org/x/crypto | Argon2id, XChaCha20 |
| Solana SDK | gagliardetto/solana-go | Go Solana 클라이언트 |
| HTTP | net/http / resty | API 호출 |
| DB | mattn/go-sqlite3 | 로컬 저장소 |
| Config | viper | 설정 관리 |
| Image | iTerm2 protocol / ansimage | 터미널 이미지 표시 |
| Backend DB | PostgreSQL + Redis | 인덱서 서버 |
| Backend API | Fiber / Echo | REST API |

## 5. External Dependencies

| Service | Purpose | Tier |
|---------|---------|------|
| Helius | Solana RPC + DAS API | Free → Pro |
| Jupiter | Swap quote/execute | Free |
| Metaplex | 토큰 메타데이터 | On-chain |
| IPFS/Arweave | 이미지/배너 업로드 | Pay-per-use |

## 6. Security Architecture

```
┌──────────────────────────────────┐
│         User's Machine           │
│                                  │
│  ┌────────────────────────────┐  │
│  │      CliMaxGo TUI          │  │
│  │                            │  │
│  │  [Password] → [Argon2id]  │  │
│  │       → [Decrypt Key]     │  │
│  │       → [Sign TX locally] │  │
│  │       → [Zero memory]     │  │
│  └────────────┬───────────────┘  │
│               │                  │
│  ┌────────────┴───────────────┐  │
│  │  ~/.climaxgo/              │  │
│  │    keystore.enc (암호화)    │  │
│  │    config.yaml             │  │
│  │    climaxgo.db (SQLite)    │  │
│  │    cache/images/           │  │
│  └────────────────────────────┘  │
└──────────────────┬───────────────┘
                   │
                   │ signed tx only
                   │ (no private key)
                   ▼
          ┌────────────────┐
          │  Solana Network │
          └────────────────┘
```

**원칙:**
1. 프라이빗키는 로컬 머신 밖으로 절대 나가지 않음
2. 서버에는 서명된 트랜잭션만 전송
3. 키스토어 파일은 비밀번호 없이 복호화 불가
4. 메모리 내 프라이빗키는 사용 즉시 제로화
5. 모든 RPC/API 호출은 TLS 필수

## 7. Data Flow

### 시세 조회
```
TUI → Market Gateway → Helius RPC → 파싱 → 테이블 렌더링
                     → Indexer API → 캔들/트렌딩 → 차트 렌더링
```

### 매매 실행
```
TUI → Trade Panel → Jupiter Quote → 유저 확인
    → Wallet Signer (로컬) → sendTransaction → confirm
    → Portfolio Engine → SQLite 기록 → 화면 갱신
```

### 이미지 표시
```
[img] 선택 + Enter
    → 캐시 확인 (~/.climaxgo/cache/images/{coin_name}.png)
    → 없으면: 메타데이터에서 URI 추출 → 다운로드 → 저장
    → iTerm2 프로토콜로 중앙 표시 (또는 ASCII art fallback)
```
