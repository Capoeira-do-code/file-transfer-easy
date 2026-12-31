#!/usr/bin/env python3
"""Exercise the real AppKit → Go → hidden Wails window path on loopback only."""
import json
import os
from pathlib import Path
import subprocess
import tempfile


def replace_once(source, before, after):
    if source.count(before) != 1:
        raise RuntimeError(f"Falta el punto de inserción de la prueba {before!r}")
    return source.replace(before, after)


root = Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(prefix="fte-tray-") as directory:
    work = Path(directory).resolve()
    file = work / "prueba con ñ.txt"
    file.write_text("test data", encoding="utf-8")
    folder = work / "Carpeta"
    folder.mkdir()
    (folder / "test.txt").write_text("nested", encoding="utf-8")
    (work / "access.json").write_text(json.dumps({
        "version": 1,
        "settings": {"localOnly": True, "language": "en", "requireApproval": True, "theme": "light", "maxUploadMB": 100,
                     "uploadDir": str(work), "pageTitle": "Prueba"},
    }), encoding="utf-8")

    main = (root / "main.go").read_text()
    main = replace_once(main, '"embed"', '"embed"\n "time"')
    main = replace_once(main, '"com.filetransfereasy.desktop"', f'"com.filetransfereasy.tray-test.{os.getpid()}"')
    main = replace_once(main, "dataDir, err := ensureDataDir()", 'dataDir := os.Getenv("FTE_TEST_DATA")')
    main = replace_once(main, "buildTray(wails, core, desktop)", '''
        buildTray(wails, core, desktop)
        if !core.Access.Settings().LocalOnly { log.Fatal("expected isolated local mode") }
        go func() {
            // Wails shows the initial window when navigation finishes.
            // Hide only after that event to exercise an already running app.
            for i:=0;i<200 && !window.IsVisible();i++ {time.Sleep(50*time.Millisecond)}
            if !window.IsVisible() {log.Fatal("initial webview never became visible")}
            desktop.HideWindow()
            time.Sleep(300*time.Millisecond)
            if window.IsVisible() { log.Fatal("window not hidden before drop") }
            const ip="192.0.2.77"
            session, err := core.Access.NewSession(ip)
            if err != nil {log.Fatal(err)}
            if _, err=core.Access.Access(session,ip,"test","María","",true);err!=nil {log.Fatal(err)}
            for i:=0;i<150;i++ {
                var ready bool
                application.InvokeSync(func(){ready=testTrayApproval()})
                if ready {break}
                time.Sleep(100*time.Millisecond)
            }
            for i:=0;i<100 && core.Access.Authorize(session,ip).Status!="allowed";i++ {time.Sleep(100*time.Millisecond)}
            if core.Access.Authorize(session,ip).Status!="allowed" || core.Access.Name(ip)!="María" || window.IsVisible(){
                log.Fatalf("tray approval status=%q remembered=%q visible=%v request=%+v",core.Access.Authorize(session,ip).Status,core.Access.Name(ip),window.IsVisible(),core.TrayApproval())
            }
            application.InvokeSync(testTrayDrop)
            for i := 0; i < 200; i++ {
                state := core.Snapshot()
                if window.IsVisible() && state.Totals.Items == 2 && state.Totals.Files == 2 &&
                   strings.HasPrefix(state.Share.URL, "http://127.0.0.1:") {
                    if err := core.StopShare(); err != nil { log.Fatal(err) }
                    if err := os.WriteFile("tray.passed", []byte("pass"), 0600); err != nil { log.Fatal(err) }
                    os.Exit(0)
                }
                time.Sleep(100*time.Millisecond)
            }
            log.Fatalf("drop did not restore window or session: %v, %v", window.IsVisible(), core.Status())
        }()
    ''')
    network = replace_once((root / "internal/app/local.go").read_text(), "func localNetwork() *net.IPNet {", """
func localNetwork() *net.IPNet {
    return &net.IPNet{IP: net.IPv4(127,0,0,1), Mask: net.CIDRMask(8,32)}
}
func unusedNetwork() *net.IPNet {""")
    bridge = replace_once((root / "tray_native_darwin.go").read_text(), '*/\nimport "C"',
                          'int fteTestTrayApproval(void); void fteTestTrayDrop(void);\n*/\nimport "C"')
    bridge += "\nfunc testTrayApproval() bool {return C.fteTestTrayApproval()!=0}\nfunc testTrayDrop() { C.fteTestTrayDrop() }\n"
    # cgo passes .m paths directly to Clang. Build the instrumented copy
    # separately and exclude the original from the overlay to avoid duplicates.
    obj = work / "tray.o"
    subprocess.run(["clang", "-c", "-DFTE_TRAY_INTEGRATION=1", "scripts/test-native-macos.m",
                    "-o", str(obj)], cwd=root, check=True)
    bridge = replace_once(bridge, "#cgo LDFLAGS:", f'#cgo LDFLAGS: "{obj}"')
    sources = {"main.go": main, "internal/app/local.go": network, "tray_native_darwin.go": bridge}
    overlay = {str(root / "tray_native_darwin.m"): ""}
    for name, text in sources.items():
        path = work / Path(name).name
        path.write_text(text)
        overlay[str(root / name)] = str(path)
    config = work / "overlay.json"
    config.write_text(json.dumps({"Replace": overlay}))
    binary = work / "tray-test"
    subprocess.run(["go", "build", "-trimpath", "-tags", "production", "-overlay", str(config),
                    "-o", str(binary), "."], cwd=root, check=True)
    env = dict(os.environ, FTE_TEST_FILE=str(file), FTE_TEST_FOLDER=str(folder), FTE_TEST_DATA=str(work))
    env.pop("FRONTEND_DEVSERVER_URL", None)
    subprocess.run([str(binary)], cwd=work, env=env, timeout=60, check=True)
    if not (work / "tray.passed").exists():
        raise SystemExit("La ventana se cerró antes de completar la prueba")
    print("PASS native approval persists the name and keeps the main window hidden")
    print("PASS native status item → Go → file + folder in local session, window shown after hidden drop")
