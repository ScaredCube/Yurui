package theme

import (
	"runtime"
	"sync"
	"weak"

	"github.com/egoist/mygo/ui"
)

var (
	ctxMu     sync.RWMutex
	ctxTokens = make(map[weak.Pointer[ui.Context]]*ui.Signal[Tokens])
)

func getOrCreateSignal(c *ui.Context, init Tokens, hasInit bool) (sig *ui.Signal[Tokens], created bool) {
	wp := weak.Make(c)
	ctxMu.Lock()
	defer ctxMu.Unlock()

	if existing, ok := ctxTokens[wp]; ok {
		return existing, false
	}

	if !hasInit {
		if mt := c.Theme(); mt != nil && mt.Dark {
			init = Dark(PresetLavender)
		} else {
			init = Light(PresetLavender)
		}
	}

	sig = ui.NewSignal(init)
	ctxTokens[wp] = sig
	runtime.AddCleanup(c, func(k weak.Pointer[ui.Context]) {
		ctxMu.Lock()
		delete(ctxTokens, k)
		ctxMu.Unlock()
	}, wp)
	return sig, true
}

// Apply binds tok to the current window context and synchronizes MyGo's native *ui.Theme.
// On first call for a window context, it initializes the theme signal directly with tok
// without triggering an OwnedWrite; subsequent calls update the signal reactively.
func Apply(tok Tokens) {
	c := ui.Current()
	if c == nil {
		return
	}
	sig, created := getOrCreateSignal(c, tok, true)
	if !created {
		sig.Set(tok)
	}
	c.SetTheme(tok.ToMyGoTheme())
}

// Signal returns the reactive Tokens reader bound to the current window context.
func Signal() ui.Reader[Tokens] {
	c := ui.Current()
	if c == nil {
		return ui.NewSignal(Light(PresetLavender))
	}
	wp := weak.Make(c)
	ctxMu.RLock()
	sig, ok := ctxTokens[wp]
	ctxMu.RUnlock()
	if ok {
		return sig
	}
	sig, _ = getOrCreateSignal(c, Tokens{}, false)
	return sig
}

// Current reactively reads the Tokens bound to the current window context.
// Call inside reactive bindings, memos, or effects.
func Current() Tokens {
	return Signal().Get()
}

// Peek reads the Tokens bound to the current window context without subscribing.
// Safe to call inside Draw callbacks, event handlers, or one-time initialization.
func Peek() Tokens {
	return Signal().Peek()
}

// Reset removes any cached Tokens entry for the current window context.
func Reset() {
	c := ui.Current()
	if c == nil {
		return
	}
	wp := weak.Make(c)
	ctxMu.Lock()
	delete(ctxTokens, wp)
	ctxMu.Unlock()
}
