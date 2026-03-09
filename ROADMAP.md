# CliMaxGo - Development Roadmap

## Phase Overview

```
주1        주2        주3        주4        주5        주6        주7        주8
├──────────┼──────────┼──────────┼──────────┼──────────┼──────────┼──────────┤
│ 설계/세팅 │  Wallet  │   TUI    │  Market  │  Trade   │  Create  │ Indexer  │ Hardening
│          │ Keystore │  Shell   │ Portfolio│ Buy/Sell │  Wizard  │ Backend  │ + Beta
└──────────┴──────────┴──────────┴──────────┴──────────┴──────────┴──────────┘
 ◄──────── MVP v0 ────────────────────────────────────►◄─── v1 ──►◄── v1+ ──►
```

## Week 1: 설계 + 프로젝트 세팅

### 산출물
- [x] PRD 작성
- [x] Architecture 문서 작성
- [x] Roadmap 작성
- [ ] Go 프로젝트 초기화 (go mod init, 디렉토리 구조)
- [ ] Makefile (build, run, test, lint)
- [ ] .gitignore
- [ ] CI 기본 세팅 (lint + test)
- [ ] devnet RPC 엔드포인트 결정 및 연결 테스트
- [ ] ADR-001: 암호화 방식 결정 (Argon2id + XChaCha20)
- [ ] ADR-002: TUI 프레임워크 결정 (Bubble Tea)
- [ ] ADR-003: 데이터 소스 결정 (Helius + Jupiter)

### Definition of Done
- `go build ./...` 성공
- `make lint` 통과
- Helius devnet RPC 호출 1회 성공

---

## Week 2: Wallet + Keystore

### 기능
- [ ] 지갑 생성 (Solana keypair 생성)
- [ ] 비밀번호 입력 UI (패스워드 마스킹)
- [ ] Argon2id 키 파생
- [ ] XChaCha20-Poly1305 암호화/복호화
- [ ] keystore.enc 파일 저장/로드
- [ ] 프라이빗키 import (raw base58)
- [ ] 잠금/해제
- [ ] 비밀번호 변경
- [ ] SOL 잔고 조회 (devnet)
- [ ] 메모리 제로화 구현
- [ ] 단위 테스트

### Definition of Done
- 지갑 생성 → 암호화 저장 → 재시작 → 비밀번호로 복호화 → 잔고 조회 성공
- 잘못된 비밀번호로 복호화 시 명확한 에러
- `go test ./internal/wallet/...` 전체 통과

---

## Week 3: TUI Shell

### 기능
- [ ] Bubble Tea 앱 구조 (메인 모델, 라우팅)
- [ ] DOS 스타일 테마 (Lip Gloss)
- [ ] Home/List 화면 (테이블 컴포넌트)
  - [ ] 컬럼: #, Name, [img], Price, 5m%, 15m%, 30m%, 1h%, Holders, MCap, Grad, Spark
  - [ ] 방향키 탐색
  - [ ] 정렬 토글
  - [ ] 검색 필터
- [ ] Coin View 화면
  - [ ] ASCII 차트 (asciigraph)
  - [ ] 가격 정보
  - [ ] 홀더 정보
  - [ ] Graduate 게이지 바
- [ ] 이미지 표시 기능
  - [ ] [img] 마커 + Enter 트리거
  - [ ] iTerm2 Inline Images Protocol
  - [ ] ASCII art fallback
  - [ ] 캐시 (~/.climaxgo/cache/images/)
- [ ] 화면 전환 (Tab, Esc, Enter)
- [ ] 에러 팝업 컴포넌트
- [ ] 키바인딩 표시 (하단 바)

### Definition of Done
- 더미 데이터로 리스트 → 상세 → 뒤로가기 네비게이션 동작
- ASCII 차트 렌더링 정상
- 이미지 팝업 정상 (iTerm2에서)
- 터미널 리사이즈 시 깨지지 않음

---

## Week 4: Market Gateway + Portfolio Engine

### 기능
- [ ] Helius RPC 클라이언트
  - [ ] 토큰 리스트 조회
  - [ ] 토큰 상세 정보
  - [ ] 잔고 조회
- [ ] WebSocket 실시간 가격 구독
- [ ] Jupiter Quote API 연동
- [ ] SQLite 초기화 + 마이그레이션
- [ ] 체결 이력 저장/조회
- [ ] Portfolio 화면 연결
  - [ ] 평균단가 계산
  - [ ] 실현/미실현 PnL
  - [ ] Win Rate
  - [ ] 자산 곡선 차트
- [ ] 캔들 캐시
- [ ] Home/List에 실 데이터 연결

### Definition of Done
- devnet 토큰 리스트가 Home 화면에 실시간 표시
- 더미 거래 데이터로 PnL 계산 정확
- WebSocket 연결 끊김 시 자동 재연결

---

## Week 5: Trade (Buy/Sell)

### 기능
- [ ] Trade 화면 UI
  - [ ] Buy/Sell 선택
  - [ ] 수량 입력
  - [ ] 예상 체결가 표시
  - [ ] 슬리피지 표시
  - [ ] Priority fee 선택 (Low/Med/High/Custom)
  - [ ] 최종 확인 (Y/N)
- [ ] Jupiter swap 트랜잭션 빌드
- [ ] 로컬 서명 (wallet signer)
- [ ] 트랜잭션 전송 + 확인 대기
- [ ] 체결 결과 → SQLite 저장
- [ ] 실패 시 팝업 알림 + 재시도 옵션
- [ ] Portfolio 자동 갱신
- [ ] devnet 테스트 (SOL airdrop → swap)

### Definition of Done
- devnet에서 SOL → 토큰 매수 → 매도 전체 흐름 성공
- 체결 후 Portfolio에 즉시 반영
- 실패 트랜잭션 팝업 정상 표시
- priority fee 옵션별 동작 확인

---

## Week 6: Coin Create Wizard (MVP v1 시작)

### 기능
- [ ] Create 위저드 UI (순차 입력)
  - [ ] Token Name
  - [ ] Ticker Symbol
  - [ ] Description
  - [ ] Image 파일 경로 입력
  - [ ] Banner 파일 경로 (선택)
  - [ ] Links (선택)
  - [ ] 최종 확인
- [ ] 이미지/배너 IPFS 업로드
- [ ] SPL 토큰 생성 (solana-go)
- [ ] Metaplex 메타데이터 등록
- [ ] 결과 표시 (토큰 주소, tx hash)
- [ ] devnet 테스트

### Definition of Done
- devnet에서 토큰 생성 → Solana Explorer에서 확인 가능
- 메타데이터 + 이미지가 정상 표시
- 생성된 토큰이 CliMaxGo 리스트에 노출

---

## Week 7: Indexer Backend

### 기능
- [ ] PostgreSQL 스키마 설계
- [ ] Redis 캐시 레이어
- [ ] Solana 블록 리스너
- [ ] 캔들 집계 (5m, 15m, 30m, 1h)
- [ ] 홀더 수 추적
- [ ] 트렌딩 랭킹 알고리즘
- [ ] REST API 서버
  - [ ] GET /tokens (리스트)
  - [ ] GET /tokens/:address (상세)
  - [ ] GET /tokens/:address/candles
  - [ ] GET /trending
- [ ] WebSocket /ws/prices
- [ ] TUI → Indexer API 연결
- [ ] 서버 배포 (Fly.io / Railway)

### Definition of Done
- Indexer가 devnet 블록을 실시간 처리
- TUI 리스트/차트가 Indexer API에서 데이터 로딩
- API 응답 < 200ms

---

## Week 8: Hardening + Beta Release

### 기능
- [ ] mainnet 연결 테스트 (소액)
- [ ] devnet/mainnet 환경 전환 설정
- [ ] 에러 핸들링 전수 점검
- [ ] 로깅 정리 (structured logs)
- [ ] 트랜잭션 감사 로그
- [ ] Recovery flow (비밀번호 분실 가이드)
- [ ] RPC 연결 끊김 복구
- [ ] 보안 리뷰 (GPT-5.4에 맡기기)
  - [ ] 키 관리 경로
  - [ ] 서명 로직
  - [ ] PnL 계산 정확성
  - [ ] 거래 실패 케이스
- [ ] README 작성
- [ ] Homebrew formula 또는 바이너리 릴리스
- [ ] Beta 배포

### Definition of Done
- mainnet에서 소액 매매 성공
- 24시간 연속 실행 시 크래시/메모리 누수 없음
- 보안 리뷰 이슈 0개
- `brew install climaxgo` 또는 바이너리 다운로드로 설치 가능

---

## Post-MVP Backlog (v2+)

| Priority | Feature | Notes |
|----------|---------|-------|
| P1 | 자체 본딩커브 온체인 프로그램 | Anchor 기반, 감사 필수 |
| P1 | Raydium graduation 자동화 | 본딩커브 충족 시 LP 생성 |
| P2 | Community Chat | WebSocket, DOS 스타일 채팅방 |
| P2 | Creator Dashboard | 내 토큰 통계, 홀더 분석 |
| P2 | Multi-wallet | 지갑 전환, 지갑별 포트폴리오 |
| P3 | Watchlist + Alerts | 가격 알림, 터미널 notification |
| P3 | Leaderboard | 트레이더 랭킹, 수익률 순위 |
| P3 | Copy-trading | 특정 지갑 추적, 자동 따라매매 |
| P4 | Scripting API | CLI 자동화용 API |
| P4 | Linux/Windows 배포 | 크로스 플랫폼 |

---

## AI Agent 활용 계획

| 시점 | Agent | Model | Role |
|------|-------|-------|------|
| 주 1-2 | 단일 | Opus 4.6 | 설계 + wallet 구현 |
| 주 3+ | TUI Agent | Sonnet 4.6 | 화면/컴포넌트 구현 |
| 주 3+ | Market Agent | Sonnet 4.6 | RPC 연동, 시세, 차트 |
| 주 5+ | Trade Agent | Sonnet 4.6 | 매매 로직 |
| 수시 | Review Agent | GPT-5.4 | 보안 리뷰, 코드 리뷰 |

**원칙:**
- 메인 개발은 Opus로 컨텍스트 유지
- 반복/구현 작업은 Sonnet으로 토큰 절약
- 크로스체크/보안은 GPT-5.4
