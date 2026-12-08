package theme

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

var (
	ctxMu     sync.RWMutex
	ctxTokens = make(map[*ui.Context]Tokens)
)

// Apply binds tok to c and synchronizes MyGo's native *ui.Theme.
func Apply(c *ui.Context, tok Tokens) {
	if c == nil {
		return
	}
	ctxMu.Lock()
	ctxTokens[c] = tok
	ctxMu.Unlock()
	c.SetTheme(tok.ToMyGoTheme())
}

// Current returns the Tokens bound to c, falling back to Dark/Light(PresetLavender)
// matching c.Theme().Dark when Apply has not been called yet.
func Current(c *ui.Context) Tokens {
	if c != nil {
		ctxMu.RLock()
		tok, ok := ctxTokens[c]
		ctxMu.RUnlock()
		if ok {
			return tok
		}
		if mt := c.Theme(); mt != nil && mt.Dark {
			return Dark(PresetLavender)
		}
	}
	return Light(PresetLavender)
}

// Reset removes any cached Tokens entry for c.
func Reset(c *ui.Context) {
	if c == nil {
		return
	}
	ctxMu.Lock()
	delete(ctxTokens, c)
	ctxMu.Unlock()
}
