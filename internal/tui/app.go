package tui

// App is the main Bubble Tea model that manages screen routing.
//
// Screen flow:
//   [HOME/LIST] ←→ [COIN VIEW] ←→ [TRADE]
//        ↕               ↕
//   [PORTFOLIO]     [IMAGE POPUP]
//        ↕
//   [WALLET]
//        ↕
//   [CREATE] (v1)

// Screen represents the active screen in the TUI.
type Screen int

const (
	ScreenHome Screen = iota
	ScreenCoin
	ScreenTrade
	ScreenPortfolio
	ScreenWallet
	ScreenCreate
)

// TODO: Implement in Week 3
// - App struct (tea.Model)
// - Init, Update, View methods
// - Screen routing logic
// - Global key bindings (Tab, Esc, q, /)
