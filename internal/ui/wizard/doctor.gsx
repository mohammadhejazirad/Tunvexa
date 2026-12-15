package wizard

import (
 "fmt"
 tui "github.com/grindlemire/go-tui"
 "tunvexa/internal/app"
)

type panel struct {
 report app.Report
 page *tui.State[int]
 setup bool
 install bool
}

func (p *panel) KeyMap() tui.KeyMap {
 back := func(e tui.KeyEvent){e.App().Stop()}
 next := func(e tui.KeyEvent){p.page.Set((p.page.Get()+1)%2)}
 return tui.KeyMap{
  tui.On(tui.Rune('q'),back), tui.On(tui.KeyEscape,back), tui.On(tui.KeyCtrlC,back),
  tui.On(tui.KeyTab,next),tui.On(tui.KeyLeft,next),tui.On(tui.KeyRight,next),
  tui.On(tui.Rune('i'),func(e tui.KeyEvent){
   if p.report.OS=="linux" && (p.report.Arch=="amd64" || p.report.Arch=="arm64"){p.page.Set(2)}
  }),
  tui.On(tui.Rune('y'),func(e tui.KeyEvent){
   if p.page.Get()==2{p.install=true;e.App().Stop()}
  }),
  tui.On(tui.KeyEnter,func(e tui.KeyEvent){
   if p.page.Get()==2{return}
   if p.page.Get()==0{next(e);return}
   p.setup=true
   e.App().Stop()
  }),
 }
}

templ (p *panel) Render(){
 <div class="flex-col p-1 h-full">
  <span class="font-bold">TUNVEXA   /   Doctor and portable setup</span>
  <br />
  if p.page.Get()==0{
   <span>{fmt.Sprintf("Platform    %s / %s",p.report.OS,p.report.Arch)}</span>
   if p.report.Distribution!=""{
    <span>{fmt.Sprintf("Host        %s %s / %s",p.report.Distribution,p.report.Version,p.report.Init)}</span>
    <span>{fmt.Sprintf("NET_ADMIN   %s",p.report.NetAdmin)}</span>
   }
   <span>{fmt.Sprintf("Core        %s",p.report.Core)}</span>
   <span>{fmt.Sprintf("TUN         %s",p.report.TUN)}</span>
   <span>{fmt.Sprintf("Tunnel      %s",p.report.Tunnel)}</span>
   <br />
   <span>Checks are local. No network request was made.</span>
   <br />
   <span>Enter  Portable setup     Esc  Back</span>
   if p.report.OS=="linux" && (p.report.Arch=="amd64" || p.report.Arch=="arm64"){
    <span>i  Review user installation</span>
   }
  }else if p.page.Get()==2{
   <span class="font-bold">Install user proxy files</span>
   <span>~/.local/lib/tunvexa/   Controller and verified core</span>
   <span>~/.config/systemd/user/tunvexad.service</span>
   <span>No downloads, root access or service activation.</span>
   <span>Tunnel is unavailable. Distribution approval pending.</span>
   <span>Undo with uninstall --user --yes. Vault retained.</span>
   <br />
   <span>y  Confirm installation     Esc  Cancel</span>
  }else{
   <span class="font-bold">Prepare this portable workspace</span>
   <span>Create or verify a private data directory and lock.</span>
   <span>No downloads, elevated privileges or system changes.</span>
   <span>Existing profiles are preserved.</span>
   <span>To undo, remove only newly created empty workspace files.</span>
   <br />
   <span>Enter  Prepare     Tab  Doctor     Esc  Cancel</span>
  }
 </div>
}
