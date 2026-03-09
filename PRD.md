# CliMaxGo - Product Requirements Document

## 1. Product Overview

**CliMaxGo**는 pump.fun에서 영감을 받은 독립적인 Solana 기반 CLI 토큰 트레이딩 플랫폼이다.
DOS 스타일 TUI(Terminal User Interface)로 토큰 리스트 조회, 매매, 포트폴리오 관리, 토큰 생성까지 모든 것을 터미널에서 처리한다.

- **체인**: Solana only
- **지갑**: 로컬 전용 (프라이빗키 로컬 저장, 로컬 서명)
- **UX**: CLI/TUI only (백엔드 서버는 데이터/인덱싱 용도로 존재)
- **통화**: USD 표시
- **타깃 OS**: macOS (초기)

## 2. Target Users

- Solana 밈코인 트레이더 (CLI 선호, 속도 중시)
- 토큰 크리에이터 (자체 토큰 발행 희망)
- 개발자/파워유저 (GUI보다 터미널 선호)

## 3. Core User Flows

### 3.1 Trader Flow
```
wallet init/import → fund → market list → coin view → buy → monitor → sell → PnL 확인 → withdraw
```

### 3.2 Creator Flow (MVP v1)
```
coin create → metadata/image upload → launch → list 노출
```

### 3.3 Community Flow (v2+)
```
chat room 입장 → DOS 스타일 메시지 → 코인별 채팅방
```

## 4. Feature Specification

### 4.1 WALLET (MVP v0)

| Feature | Description |
|---------|-------------|
| 지갑 생성 | 비밀번호 입력 → Solana keypair 생성 → 암호화 저장 |
| 프라이빗키 Import | raw private key 입력 → 비밀번호로 암호화 저장 |
| 잠금/해제 | 비밀번호 기반 lock/unlock |
| 비밀번호 변경 | 기존 비밀번호 확인 후 변경 |
| 잔고 조회 | SOL 잔고 표시 |
| 지갑 수 | 초기 1지갑, v1에서 멀티지갑 |

**보안 요구사항:**
- 프라이빗키는 절대 네트워크로 전송하지 않음
- 저장: Argon2id로 비밀번호 → encryption key 파생 → XChaCha20-Poly1305로 암호화
- 파일 위치: `~/.climaxgo/keystore.enc`
- 파일 내용: 암호화된 private key + salt + nonce (비밀번호 자체는 저장 안 함)
- 메모리: 사용 후 즉시 제로화

### 4.2 HOME / MARKET LIST (MVP v0)

DOS 스타일 테이블로 토큰 리스트 표시.

**컬럼:**

| Column | Description |
|--------|-------------|
| # | 순번 |
| Name/Ticker | 토큰 이름 |
| [img] | 이미지 존재 표시, Enter로 다운로드/표시 |
| Price | 현재가 (USD) |
| 5m% | 5분 변동률 |
| 15m% | 15분 변동률 |
| 30m% | 30분 변동률 |
| 1h% | 1시간 변동률 |
| Holders | 홀더 수 |
| MCap | 시가총액 |
| Grad | Graduate 게이지 (진행률 %) |
| Spark | ASCII 스파크라인 (미니 차트) |

**기능:**
- 키보드 방향키로 탐색
- 정렬: 컬럼 헤더에서 Enter로 토글 (asc/desc)
- 필터: 검색 입력
- Enter: 코인 상세 화면 진입
- [img]에서 Enter: 이미지 다운로드 → 터미널 중앙에 표시 (iTerm2 Inline Images Protocol, fallback: ASCII art)
  - 파일명: `~/.climaxgo/cache/images/{coin_name}.png`

### 4.3 COIN VIEW (MVP v0)

| Section | Content |
|---------|---------|
| ASCII Chart | 가격 차트 (스파크라인 확대 버전) |
| Price Info | 현재가, 변동률, 고/저 |
| Trade Info | 최근 체결 내역 |
| Holders | 홀더 수, 변화 추이 |
| Graduation | 게이지 바 + 퍼센트 |
| My Position | 보유량, 평균단가, 현재 손익 (보유 시) |

### 4.4 TRADE (MVP v0)

| Step | Description |
|------|-------------|
| 1 | buy 또는 sell 선택 |
| 2 | 수량 입력 (SOL 또는 토큰 수량) |
| 3 | 예상 체결가, 슬리피지, 수수료, priority fee 표시 |
| 4 | Priority fee 선택: Low / Medium / High / Custom |
| 5 | 최종 확인 (Y/N) |
| 6 | 로컬 서명 → 전송 → 결과 표시 |
| 7 | 실패 시 CLI 내 팝업 알림 |

**스왑 소스:** Jupiter Aggregator API

### 4.5 PORTFOLIO (MVP v0)

| Item | Description |
|------|-------------|
| Total Value | 총 자산 (USD) |
| SOL Balance | SOL 잔고 |
| Unrealized PnL | 미실현 손익 |
| Realized PnL | 실현 손익 |
| Win Rate | 승률 |
| Positions | 현재 보유 토큰 리스트 |
| History | 체결 이력 |
| Asset Curve | 자산 변화 ASCII 차트 |

### 4.6 COIN CREATE (MVP v1)

위저드 형태로 순차 입력:

| Step | Field |
|------|-------|
| 1 | Token Name |
| 2 | Ticker Symbol |
| 3 | Description |
| 4 | Image (로컬 파일 경로, e.g. `/path/to/logo.png`) |
| 5 | Banner (로컬 파일 경로, 선택) |
| 6 | Links (website, twitter 등, 선택) |
| 7 | 확인 → SPL 토큰 생성 + 메타데이터 업로드 |
| 8 | 결과: 토큰 주소, 트랜잭션 해시 표시 |

### 4.7 COMMUNITY CHAT (v2+)

- 코인별 채팅방
- DOS 스타일 텍스트 채팅
- 방향키/Enter로 방 이동
- WebSocket 기반 실시간 메시지

## 5. Non-Functional Requirements

| Category | Requirement |
|----------|-------------|
| Performance | 리스트 로딩 < 2초, 트레이드 확인 < 1초 |
| Security | 프라이빗키 로컬 only, 모든 서명 로컬 |
| Network | devnet 테스트 후 mainnet 배포 |
| Storage | SQLite 로컬 DB (watchlist, history, cache) |
| Image | iTerm2 프로토콜 우선, ASCII art fallback |

## 6. Out of Scope (현재)

- 자체 본딩커브/런치패드 온체인 프로그램 (v2)
- Raydium 자동 상장 (v2)
- 스나이핑/자동매매/조건부 매매 (v2)
- 멀티지갑 (v1)
- 멀티체인 (미정)
- 원화/세금 계산
- 모바일
- Linux/Windows 배포 (추후)

## 7. MVP Phases

### MVP v0 (주 1-5)
Wallet, Market List, Coin View, ASCII Chart, Buy/Sell, Portfolio, PnL, History

### MVP v1 (주 6-7)
Coin Create, Metadata Upload, Watchlist, Alerts, Multi-wallet

### v2 (주 8+)
자체 런치패드, 본딩커브, Raydium graduation, Creator Dashboard, Community Chat, Leaderboard, Copy-trading, Scripting API
