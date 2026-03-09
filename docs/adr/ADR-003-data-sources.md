# ADR-003: Data Sources

## Status
Accepted

## Context
CliMaxGo는 Solana 온체인 데이터(토큰 정보, 가격, 잔고)와 스왑 실행이 필요하다. 합법적이고 안정적인 데이터 소스를 선택해야 한다.

## Decision

### RPC Provider: Helius

**선택 이유:**
- Solana 특화 RPC, DAS (Digital Asset Standard) API 지원
- 무료 티어: 50,000 credits/일 (devnet 무제한)
- WebSocket 지원
- getProgramAccounts, getTokenAccountsByOwner 등 필수 메서드 지원
- 안정성, 속도 검증됨

**사용 계획:**
- devnet: Helius 무료 또는 공식 `api.devnet.solana.com`
- mainnet: Helius Pro ($50-200/월, 사용량에 따라)
- fallback: QuickNode 또는 Triton

### Swap: Jupiter Aggregator

**선택 이유:**
- Solana DEX 집계기 표준
- 최적 경로/가격 자동 탐색
- 무료 API (rate limit 있음)
- v6 API: quote → swap instruction → 로컬 서명 → 전송

**API 흐름:**
```
1. GET /quote?inputMint=SOL&outputMint=TOKEN&amount=N&slippageBps=100
2. POST /swap  (quote 결과 전달)
3. 로컬에서 트랜잭션 서명
4. sendTransaction via RPC
```

### Token Metadata: Metaplex + On-chain

- 토큰 이름, 심볼, 이미지 URI: Metaplex Token Metadata Program
- Helius DAS API로 메타데이터 일괄 조회 가능
- 이미지 다운로드: URI에서 직접 fetch → 로컬 캐시

### 이미지/미디어 업로드: IPFS (via Pinata 또는 NFT.Storage)

토큰 생성 시 이미지 업로드 목적.
- Pinata: 무료 1GB, API 간단
- Arweave: 영구 저장이지만 유료
- MVP에서는 Pinata IPFS 사용

### 캔들/차트 데이터

**MVP (서버 없이):**
- Jupiter Price API v2 (실시간 가격)
- 로컬 SQLite에 가격 기록 → 자체 캔들 생성

**주 7 이후 (Indexer Backend):**
- Solana 블록 리스닝 → 거래 파싱 → 캔들 집계
- PostgreSQL 저장 → API 제공

### Graduate/Bonding Curve 진행률

CliMaxGo 자체 본딩커브는 v2이므로, MVP에서는:
- 토큰의 유동성 풀 상태를 온체인에서 조회
- 풀 크기 대비 진행률 계산 (자체 기준 정의)
- v2에서 정식 본딩커브 프로그램 배포 후 정확한 graduation 로직 구현

## Rate Limits & Cost

| Service | Free Tier | Paid |
|---------|-----------|------|
| Helius RPC | 50K credits/day | $50+/mo |
| Jupiter API | 600 req/min | N/A |
| Pinata IPFS | 1GB storage | $20/mo |
| Solana devnet | Unlimited | Free |

1,000명 기준 예상 월 비용: **$110-310/월**

## Alternatives Considered

| Option | Rejected Reason |
|--------|----------------|
| Alchemy | Solana 지원 있으나 Helius 대비 DAS API 약함 |
| Birdeye API | 유료, 무료 티어 제한적 |
| Raydium SDK | Jupiter가 더 넓은 DEX 커버리지 |
| 자체 Geyser 플러그인 | 인프라 복잡, MVP에 과도 |

## Consequences
- Helius API 키 필요 (환경 변수로 관리)
- Jupiter API 변경 시 클라이언트 업데이트 필요
- devnet과 mainnet 간 엔드포인트 전환 로직 필요
- 무료 티어로 시작, 사용자 증가 시 유료 전환
