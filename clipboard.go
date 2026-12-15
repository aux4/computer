package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"
)

// Scripts receive data on stdin or in environment variables, never as source.
const macClipboard = `ObjC.import("AppKit")
function run(a){
 const b=$.NSPasteboard.generalPasteboard, image=a[1]=="png"
 switch(a[0]){
 case "formats":return (ObjC.deepUnwrap(b.types)||[]).join("\n")
 case "stamp":return String(b.changeCount)
 case "clear":b.clearContents;break
 case "write":
 let d=$.NSFileHandle.fileHandleWithStandardInput.readDataToEndOfFile
 b.clearContents
 if(!b.setDataForType(d,image?$.NSPasteboardTypePNG:$.NSPasteboardTypeString))throw Error("Clipboard refused data")
 break
 case "read":
 let out=b.dataForType(image?$.NSPasteboardTypePNG:$.NSPasteboardTypeString)
 if(image&&!out.js){let t=b.dataForType($.NSPasteboardTypeTIFF);if(t.js)out=$.NSBitmapImageRep.imageRepWithData(t).representationUsingTypeProperties($.NSBitmapImageFileTypePNG,$.NSDictionary.dictionary)}
 if(!out.js)throw Error("Requested format unavailable")
 $.NSFileHandle.fileHandleWithStandardOutput.writeData(out)
 }
}`
const winClipboard = `$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
$c=[Windows.Forms.Clipboard]
$png=$env:AUX4_CLIP_TYPE -eq 'png'
switch($env:AUX4_CLIP_OP){
 'formats' {$d=$c::GetDataObject();if($d){$d.GetFormats()}}
 'stamp' {Add-Type 'using System.Runtime.InteropServices; public class Clip { [DllImport("user32.dll")] public static extern uint GetClipboardSequenceNumber(); }';[Clip]::GetClipboardSequenceNumber()}
 'clear' {$c::Clear()}
 'write' {$s=[IO.MemoryStream]::new();[Console]::OpenStandardInput().CopyTo($s);$s.Position=0
 if($png){$c::SetImage([Drawing.Image]::FromStream($s))}else{$c::SetText([Text.Encoding]::UTF8.GetString($s.ToArray()))}}
 'read' {$s=[Console]::OpenStandardOutput()
 if($png){$m=[IO.MemoryStream]::new();$c::GetImage().Save($m,[Drawing.Imaging.ImageFormat]::Png);$m.WriteTo($s)}
 else{if(!$c::ContainsText()){throw 'No clipboard text'};$b=[Text.Encoding]::UTF8.GetBytes($c::GetText());$s.Write($b,0,$b.Length)}}
}`

func clipIO(op, kind string, data []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.CommandContext(ctx, "/usr/bin/osascript", "-l", "JavaScript", "-e", macClipboard, op, kind)
	case "windows":
		c = exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-STA", "-Command", winClipboard)
		c.Env = append(os.Environ(), "AUX4_CLIP_OP="+op, "AUX4_CLIP_TYPE="+kind)
	default:
		if op == "clear" {
			return clearSelection()
		}
		target := "UTF8_STRING"
		if kind == "png" {
			target = "image/png"
		}
		if op == "formats" {
			target = "TARGETS"
		}
		mode := "-o"
		if op == "write" {
			mode = "-i"
		}
		c = exec.CommandContext(ctx, "xclip", "-selection", "clipboard", mode, "-target", target)
		if op == "write" {
			c.Stdin = bytes.NewReader(data)
			return nil, c.Run()
		}
	}
	c.Stdin = bytes.NewReader(data)
	out, e := c.Output()
	if e != nil {
		if exit, ok := e.(*exec.ExitError); ok {
			return nil, fmt.Errorf("clipboard %s: %s", op, strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, e
	}
	return out, nil
}
func clipStamp() ([]byte, error) {
	if runtime.GOOS != "linux" {
		return clipIO("stamp", "", nil)
	}
	formats, e := clipIO("formats", "", nil)
	if e != nil {
		if strings.Contains(e.Error(), "not available") {
			return nil, nil
		}
		return nil, e
	}
	h := sha256.New()
	h.Write(formats)
	for _, kind := range []string{"text", "png"} {
		if data, e := clipIO("read", kind, nil); e == nil {
			h.Write(data)
		}
	}
	return h.Sum(nil), nil
}
func clipboard(op string, f options) (observation, error) {
	switch op {
	case "formats":
		out, e := clipIO(op, "", nil)
		if runtime.GOOS == "linux" && e != nil && strings.Contains(e.Error(), "not available") {
			e = nil
		}
		return observation{"formats": strings.FieldsFunc(string(out), func(r rune) bool { return r == '\r' || r == '\n' })}, e
	case "clear":
		_, e := clipIO(op, "", nil)
		return observation{"cleared": e == nil}, e
	case "watch":
		last, e := clipStamp()
		if e != nil {
			return nil, e
		}
		return nil, repeatEvents(f, func() (observation, error) {
			stamp, e := clipStamp()
			if e != nil || bytes.Equal(last, stamp) {
				return nil, e
			}
			last = stamp
			return observation{"event": "clipboard.changed"}, nil
		})
	}
	kind := "text"
	path := firstNonEmpty(f["file"], f["output"])
	if strings.EqualFold(filepath.Ext(path), ".png") {
		kind = "png"
	}
	var data []byte
	var e error
	if op == "write" {
		if (f["file"] == "") == (f["text"] == "") {
			return nil, fmt.Errorf("choose --file or --text")
		}
		data = []byte(f["text"])
		if path != "" {
			data, e = os.ReadFile(path)
			if e != nil {
				return nil, e
			}
		}
		if kind == "png" {
			if _, e = png.Decode(bytes.NewReader(data)); e != nil {
				return nil, e
			}
		} else if !utf8.Valid(data) {
			return nil, fmt.Errorf("expected UTF-8 text or .png")
		}
		_, e = clipIO(op, kind, data)
	} else {
		data, e = clipIO(op, kind, nil)
		if e == nil {
			e = os.WriteFile(path, data, 0600)
		}
	}
	return observation{"format": kind, "bytes": len(data), "file": path}, e
}
