//go:build darwin || windows

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

const macOverlay = `ObjC.import("AppKit")
function run(a){
 const app=$.NSApplication.sharedApplication
 app.setActivationPolicy($.NSApplicationActivationPolicyAccessory)
 const img=$.NSImage.alloc.initWithContentsOfFile(a[0]+"/overlay.png"),s=img.size
 const rect=$.NSMakeRect(Number(a[1]),$.NSScreen.screens.firstObject.frame.size.height-Number(a[2])-s.height,s.width,s.height)
 const w=$.NSWindow.alloc.initWithContentRectStyleMaskBackingDefer(rect,0,2,false)
 w.opaque=false;w.backgroundColor=$.NSColor.clearColor;w.ignoresMouseEvents=true;w.level=25;w.hasShadow=false
 w.contentView=$.NSImageView.imageViewWithImage(img)
 w.orderFrontRegardless
 $.NSFileManager.defaultManager.createFileAtPathContentsAttributes(a[0]+"/ready",$.NSData.data,$.NSDictionary.dictionary)
 $.NSRunLoop.currentRunLoop.runUntilDate($.NSDate.dateWithTimeIntervalSinceNow(65))
}`
const winOverlay = `$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -ReferencedAssemblies System.Windows.Forms -TypeDefinition '
public class Overlay : System.Windows.Forms.Form {
 protected override bool ShowWithoutActivation { get {return true;} }
 protected override System.Windows.Forms.CreateParams CreateParams {get{var p=base.CreateParams;p.ExStyle|=0x080800A0;return p;}}
}'
$w=[Overlay]::new()
$w.FormBorderStyle='None';$w.ShowInTaskbar=$false;$w.TopMost=$true;$w.StartPosition='Manual'
$w.BackColor=[Drawing.Color]::Magenta;$w.TransparencyKey=$w.BackColor
$w.BackgroundImage=[Drawing.Image]::FromFile((Join-Path $env:AUX4_DIR 'overlay.png'))
$w.Size=$w.BackgroundImage.Size;$w.Location=[Drawing.Point]::new([int]$env:AUX4_X,[int]$env:AUX4_Y)
$w.Show();[IO.File]::WriteAllText((Join-Path $env:AUX4_DIR 'ready'),'')
[Windows.Forms.Application]::Run($w)`

func displayOverlay(dir string, x, y int, dur time.Duration) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("/usr/bin/osascript", "-l", "JavaScript", "-e", macOverlay, dir, fmt.Sprint(x), fmt.Sprint(y))
	} else {
		cmd = exec.Command("powershell.exe", "-NoProfile", "-STA", "-NonInteractive", "-Command", winOverlay)
		cmd.Env = append(os.Environ(), "AUX4_DIR="+dir, fmt.Sprint("AUX4_X=", x), fmt.Sprint("AUX4_Y=", y))
	}
	var msg bytes.Buffer
	cmd.Stderr = &msg
	if e := cmd.Start(); e != nil {
		return e
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	end := time.Now().Add(4 * time.Second)
	ready := false
	for visible(dir) && time.Now().Before(end) {
		select {
		case e := <-done:
			return fmt.Errorf("overlay exited: %v %s", e, msg.String())
		case <-time.After(40 * time.Millisecond):
		}
		if !ready {
			if _, e := os.Stat(filepath.Join(dir, "ready")); e == nil {
				ready = true
				end = time.Now().Add(dur)
			}
		}
	}
	cmd.Process.Kill()
	<-done
	return nil
}
