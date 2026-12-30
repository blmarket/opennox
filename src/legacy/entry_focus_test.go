package legacy

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
)

type entryFocusClient struct {
	testClient
	enabled bool
}

func (c *entryFocusClient) SetTextInput(enabled bool) { c.enabled = enabled }
func (c *entryFocusClient) GetTextEditBuf() string    { return "" }

func TestEntryFocusDestroyed(t *testing.T) {
	lang := filepath.Join(t.TempDir(), "strings.json")
	require.NoError(t, os.WriteFile(lang, []byte(`{"lang":6}`), 0600))
	require.NoError(t, newTestServer(t).Strings().ReadJSON(lang))

	oldClient := GetClient
	oldBuffer, oldEntry := dword_5d4594_1193348, dword_5d4594_1193352
	defer func() {
		GetClient = oldClient
		dword_5d4594_1193348, dword_5d4594_1193352 = oldBuffer, oldEntry
	}()
	g := gui.New(nil)
	defer g.DestroyAll()
	c := &entryFocusClient{testClient: testClient{c: &client.Client{GUI: g}}}
	GetClient = func() Client { return c }
	dword_5d4594_1193348 = 1

	parent := g.NewWindowRaw(nil, 0, 0, 0, 100, 40, nil)
	entry := g.NewWindowRaw(parent, 0, 0, 0, 80, 20, gui.WrapFuncC(winProc_nox_xxx_wndEditProcPre_488710))
	entry.DrawData().Style = gui.StyleEntryField
	data := &nox_entryField_data{max_len: 16}
	entry.WidgetData = unsafe.Pointer(data)
	entry.Focus()
	addr := uint32(uintptr(entry.C()))
	require.True(t, c.enabled)
	require.Equal(t, addr, dword_5d4594_1193352)
	nox_xxx_onChar_488BD0('a')
	require.Equal(t, uint16('a'), data.text[0])

	parent.Destroy()
	require.Nil(t, g.Focused())
	require.False(t, c.enabled)
	require.Zero(t, dword_5d4594_1193352)
	g.FreeDestroyed()
	nox_xxx_onChar_488BD0('v')

	// Even a stale address must not route text into a different widget.
	other := g.NewWindowRaw(nil, 0, 0, 0, 80, 20, focusable)
	other.Focus()
	dword_5d4594_1193352 = addr
	nox_xxx_onChar_488BD0('v')
	dword_5d4594_1193352 = uint32(uintptr(other.C()))
	other.WidgetData = unsafe.Pointer(data)
	nox_xxx_onChar_488BD0('v')
	require.Equal(t, uint16(1), data.text_len)
	other.DrawData().Style = gui.StyleEntryField
	other.WidgetData = nil
	nox_xxx_onChar_488BD0('v')
}
