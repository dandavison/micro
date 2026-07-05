package main

import (
	"testing"

	"github.com/micro-editor/micro/v2/internal/action"
	"github.com/micro-editor/micro/v2/internal/clipboard"
	ulua "github.com/micro-editor/micro/v2/internal/lua"
	"github.com/stretchr/testify/assert"
)

// KillLine cuts to end of line, then (when at EOL) cuts the joining newline,
// accumulating both into one clipboard entry so kill-kill-paste is net-zero.
func TestKillLine(t *testing.T) {
	file := createTestFile(t, "hello world\nsecond line\n")
	openFile(file)

	bp := action.MainTab().CurPane()
	if bp == nil {
		t.Fatal("no active pane")
	}
	bp.Cursor.X, bp.Cursor.Y = 0, 0
	bp.Cursor.StoreVisualX()

	bp.KillLine()
	clip, _ := clipboard.Read(clipboard.ClipboardReg)
	assert.Equal(t, "hello world", clip)
	assert.Equal(t, "\nsecond line\n", string(bp.Buf.Bytes()))

	bp.KillLine()
	clip, _ = clipboard.Read(clipboard.ClipboardReg)
	assert.Equal(t, "hello world\n", clip, "consecutive kills accumulate")
	assert.Equal(t, "second line\n", string(bp.Buf.Bytes()))

	bp.Paste()
	assert.Equal(t, "hello world\nsecond line\n", string(bp.Buf.Bytes()),
		"kill-kill-yank is net-zero")
}

// The micro/clipboard package is exposed to Lua plugins: registers round-trip
// and the read-append-write accumulation pattern works.
func TestClipboardLuaExposure(t *testing.T) {
	L := ulua.L
	L.SetGlobal("clip", LuaImport("micro/clipboard"))

	err := L.DoString(`
		clip.Write("foo", clip.ClipboardReg)
		local prev = clip.Read(clip.ClipboardReg)
		clip.Write(prev .. "\n", clip.ClipboardReg)
		result = clip.Read(clip.ClipboardReg)
	`)
	assert.NoError(t, err)
	assert.Equal(t, "foo\n", L.GetGlobal("result").String())
}
