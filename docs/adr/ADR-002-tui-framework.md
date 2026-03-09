# ADR-002: TUI Framework Selection

## Status
Accepted

## Context
CliMaxGo는 DOS 스타일 터미널 UI가 핵심이다. Go 생태계에서 TUI 프레임워크를 선택해야 한다.

## Decision

### Framework: Bubble Tea + Lip Gloss

**Bubble Tea** (github.com/charmbracelet/bubbletea)
- Elm 아키텍처 기반 (Model-Update-View)
- 상태 관리가 명확하고 테스트 가능
- Charm 생태계 (bubbles, lip gloss, glamour) 연동
- 활발한 유지보수, Go TUI 사실상 표준

**Lip Gloss** (github.com/charmbracelet/lipgloss)
- 선언적 스타일링
- DOS 스타일 테마 구현에 적합 (색상, 보더, 패딩)

**차트:** asciigraph (github.com/guptarohit/asciigraph)
- 가벼운 ASCII 라인 차트
- 스파크라인 + 확대 차트 모두 가능

**이미지:** ansimage 또는 직접 iTerm2 프로토콜 구현
- iTerm2 Inline Images Protocol (macOS 우선)
- fallback: ASCII art 변환

## Screen Architecture
```
App (tea.Model)
├── HomeScreen      # 코인 리스트 테이블
├── CoinScreen      # 상세 + 차트
├── TradeScreen     # 매매 패널
├── PortfolioScreen # 포트폴리오
├── WalletScreen    # 지갑 관리
├── CreateScreen    # 토큰 생성 (v1)
└── Popup           # 에러/알림 오버레이
```

각 Screen은 독립된 `tea.Model`로 구현. App 레벨에서 라우팅.

## Alternatives Considered

| Option | Rejected Reason |
|--------|----------------|
| tview (rivo/tview) | tcell 기반, 위젯 풍부하지만 Elm 아키텍처 아님, 테스트 어려움 |
| termui | 대시보드 용도, 인터랙티브 앱에는 제한적 |
| gocui | 유지보수 느림, Bubble Tea 대비 생태계 작음 |
| tui-go | 유지보수 중단 |

## Consequences
- Charm 생태계 의존성 (bubbletea, bubbles, lipgloss)
- Elm 아키텍처 학습 필요 (Init, Update, View 패턴)
- 화면별 독립 모델로 관심사 분리 깔끔
- 터미널 호환성은 Bubble Tea가 내부 처리 (xterm, iTerm2, Terminal.app)
