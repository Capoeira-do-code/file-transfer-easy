#!/usr/bin/env python3
"""Exercise native file drops and provider switching with no public tunnel.

Run from a graphical session after generating icons. Go overlays keep the
test-only network, isolated settings and simulated OS paths out of the build.
"""
import json
import os
from pathlib import Path
import platform
import subprocess
import tempfile


def replace_once(source, old, new):
    if source.count(old) != 1:
        raise RuntimeError(f"No se pudo preparar la prueba aislada en {old!r}")
    return source.replace(old, new)


root = Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(prefix="fte-drop-") as directory:
    work = Path(directory).resolve()
    file = work / "prueba con ñ.txt"
    file.write_text("test data", encoding="utf-8")
    folder = work / "Carpeta"
    folder.mkdir()
    (folder / "test.txt").write_text("nested", encoding="utf-8")
    config = work / "settings"
    config.mkdir()
    (config / "access.json").write_text(json.dumps({
        "version": 1,
        "settings": {"localOnly": True, "theme": "light", "maxUploadMB": 100,
                     "uploadDir": str(work), "pageTitle": "Prueba"},
    }), encoding="utf-8")

    original = root / "main.go"
    main = original.read_text(encoding="utf-8")
    main = replace_once(main, '"com.filetransfereasy.desktop"', f'"com.filetransfereasy.test.{os.getpid()}"')
    main = replace_once(main, "dataDir, err := ensureDataDir()", 'dataDir := os.Getenv("FTE_TEST_DATA")')
    main = replace_once(main, "if window.Name()", '''
            if message == "test:ready" {
                go window.(*application.WebviewWindow).InitiateFrontendDropProcessing(
                    []string{os.Getenv("FTE_TEST_FILE"), os.Getenv("FTE_TEST_FOLDER")}, 300, 240)
                return
            }
            if message == "test:published" {
                if core.Status() != app.StatusChecking { os.Exit(3) }
                app.PublishFixture <- struct{}{}
                return
            }
            if message == "test:pass" {
                if core.Status() == app.StatusStopped && !core.Access.Settings().LocalOnly {
                    if err := os.WriteFile("test.passed", []byte("pass"), 0600); err != nil { log.Fatal(err) }
                    os.Exit(0)
                }
                os.Exit(2)
            }
            if strings.HasPrefix(message, "test:fail") { log.Fatal(message) }
            if window.Name()''')
    # Go calls the same method for a drop from the OS. The real webview must
    # hand it back to Go, receive SSE state and render both rows and the QR.
    main = replace_once(main, "configureWindowIcon(window)", '''configureWindowIcon(window)
    window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
        window.ExecJS(`(async function() {
            const byID = id => document.getElementById(id);
            const state = async () => {
                const res = await fetch("/api/state", {headers: {"X-FTE-Token": window.__FTE_TOKEN__}});
                if (!res.ok) throw Error("state HTTP " + res.status);
                return res.json();
            };
            const waitFor = async (label, check) => {
                const deadline = performance.now() + 20000;
                while (performance.now() < deadline) {
                    if (await check()) return;
                    await new Promise(resolve => setTimeout(resolve, 100));
                }
                throw Error(label + " (" + document.visibilityState + "): " + document.body.innerText);
            };
            const readyQR = () => !byID("qr-wrap").hidden && byID("qr-img").naturalWidth > 0;
            const qrPixels = () => {
                // Identical codes can have different blob: URLs after a re-render.
                const canvas = document.createElement("canvas");
                canvas.width = canvas.height = byID("qr-img").naturalWidth;
                canvas.getContext("2d").drawImage(byID("qr-img"), 0, 0);
                return canvas.toDataURL();
            };
            const toggle = byID("btn-share-toggle");
            const stop = async () => {
                toggle.click();
                await waitFor("stop", () => toggle.dataset.mode === "start" && !toggle.disabled && byID("qr-wrap").hidden);
            };
            const startCloudflare = async () => {
                toggle.click();
                await waitFor("publishing", () => byID("phase-publish").getAttribute("aria-current") === "step"
                    && readyQR() && !toggle.disabled);
                const {share} = await state();
                if (!share.attempt || share.provider !== "cloudflare" || share.status !== "checking" || share.url)
                    throw Error("unexpected Cloudflare attempt");
                if (!byID("btn-copy").disabled || byID("link-foot").hidden || byID("qr-caption").textContent !== "QR local")
                    throw Error("wrong pending actions");
                if (!share.lanUrl.startsWith("http://127.0.0.1:") || share.lanUrl !== byID("lan-url").textContent)
                    throw Error("missing local fallback");
                return {share, code: qrPixels()};
            };
            const checkPublished = async (provider, pending) => {
                await waitFor(provider + " published", () => !byID("btn-copy").disabled && readyQR()
                    && byID("url-text").textContent.startsWith("https://" + provider + ".fixture.invalid/s/"));
                const {share, settings} = await state();
                if (share.provider !== provider || share.status !== "live" || share.url !== byID("url-text").textContent)
                    throw Error("wrong public link");
                const switched = provider !== pending.share.provider;
                if (!share.attempt || switched !== (share.attempt !== pending.share.attempt))
                    throw Error("wrong provider attempt");
                if (new URL(share.url).pathname === new URL(share.lanUrl).pathname)
                    throw Error("public and local links share a token");
                if (settings.provider !== "cloudflare") throw Error("session changed the default provider");
                if (share.lanUrl !== pending.share.lanUrl || share.lanUrl !== byID("lan-url").textContent)
                    throw Error("local link changed");
                if (qrPixels() === pending.code) throw Error("public QR still points to LAN");
                byID("btn-network-qr").click();
                await waitFor("local QR again", () => byID("qr-caption").textContent === "QR local" && readyQR());
                if (qrPixels() !== pending.code) throw Error("local QR changed");
            };
            await waitFor("boot", () => byID("network-summary").textContent === "Solo red local");
            await waitFor("artwork", () => document.querySelector(".artwork").naturalWidth > 0);
            window._wails.invoke("test:ready");
            await waitFor("drop", () => byID("items-list").children.length === 2);
            await waitFor("QR", readyQR);
            if (!byID("url-text").textContent.startsWith("http://127.0.0.1:")) throw Error("unexpected URL");
            byID("qr-wrap").click();
            if (!byID("qr-dialog").open) throw Error("QR dialog did not open");
            byID("qr-close").click();
            await stop();
            byID("btn-settings").click();
            await waitFor("settings", () => byID("settings-dialog").open);
            byID("setting-network").value = "internet";
            byID("setting-network").dispatchEvent(new Event("change", {bubbles:true}));
            byID("tab-internet").click();
            if (!document.querySelector('#setting-provider input[value="cloudflare"]:checked') ||
                !byID("setting-provider-prompt").checked) throw Error("unexpected provider defaults");
            byID("settings-save").click();
            await waitFor("mode", () => !byID("settings-dialog").open &&
                byID("network-summary").textContent === "Público por internet");
            const first = await startCloudflare();
            await waitFor("elapsed clock", () => byID("time-elapsed").textContent !== "0:00");
            // Advance only this test webview's clock. Leave the Go session, SSE
            // and timer callbacks intact, without making every build wait 30 s.
            const now = Date.now;
            Date.now = () => now() + 31000;
            try {
                await waitFor("provider suggestion", () => {
                    // Occluded WKWebViews suppress the automatic suggestion by
                    // design. An explicit request must still open the same UI.
                    if (document.hidden && !byID("provider-dialog").open) byID("btn-provider").click();
                    return byID("provider-dialog").open;
                });
                byID("provider-hide").click();
                byID("provider-cancel").click();
                await waitFor("keep waiting", async () => !byID("provider-dialog").open &&
                    (await state()).settings.hideProviderPrompt);
            } finally { Date.now = now; }
            window._wails.invoke("test:published");
            await checkPublished("cloudflare", first);
            await stop();

            const second = await startCloudflare();
            if (first.share.attempt === second.share.attempt) throw Error("reused attempt after stop");
            if (!(await state()).settings.hideProviderPrompt) throw Error("prompt preference lost");
            if (byID("btn-provider").hidden || byID("btn-provider").disabled) throw Error("manual switch unavailable");
            byID("btn-provider").click();
            await waitFor("manual provider dialog", () => byID("provider-dialog").open);
            if (document.querySelector('#provider-options input[value="cloudflare"]'))
                throw Error("current provider offered as a replacement");
            document.querySelector('#provider-options input[value="localhost.run"]').click();
            document.querySelector('#provider-options input[value="pinggy"]').click();
            if (!byID("provider-confirm").textContent.includes("Pinggy")) throw Error("wrong switch confirmation");
            byID("provider-confirm").click();
            await waitFor("switch accepted", () => !byID("provider-dialog").open);
            await checkPublished("pinggy", second);
            if (!byID("link-description").textContent.includes("Pinggy")) throw Error("stale provider label");
            await stop();
            window._wails.invoke("test:pass");
        })().catch(err => window._wails.invoke("test:fail " + String(err)))`)
    })''')
    # Replace all network dependencies before the app starts. Both listeners
    # bind to loopback. The standalone build never sees these test hooks.
    core = root / "internal/app/app.go"
    app = replace_once(core.read_text(encoding="utf-8"), "go a.broadcastLoop()", """
    a.localNetwork = func() *net.IPNet {
        return &net.IPNet{IP: net.IPv4(127,0,0,1), Mask: net.CIDRMask(8,32)}
    }
    a.newTunnel = func(provider string) tunnelRunner { return fixtureTunnel{provider, a} }
    a.checkRoute = func(context.Context, string, string) bool { return true }
    a.waitDNS = func(ctx context.Context, base string, _ tunnel.Logf) bool {
        if base != "https://cloudflare.fixture.invalid" { panic("unexpected DNS lookup") }
        token := a.ShareToken()
        select {
        case <-ctx.Done(): cancelledFixture <- token; return false
        case <-PublishFixture: return true
        }
    }
    go a.broadcastLoop()
""")
    app += """
var PublishFixture = make(chan struct{}, 1)
var cancelledFixture = make(chan string, 1)
type fixtureTunnel struct { provider string; app *App }
func (t fixtureTunnel) Start(context.Context, int, func(error)) (string,error) {
    if t.provider == "pinggy" {
        select {
        case previous := <-cancelledFixture:
            if previous == "" || previous == t.app.ShareToken() { panic("public token was not rotated") }
        default:
            panic("previous Cloudflare attempt was not cancelled")
        }
    }
    return "https://" + t.provider + ".fixture.invalid", nil
}
func (fixtureTunnel) Stop() {}
func (fixtureTunnel) Running() bool { return true }
"""
    for path, text in [(original, main), (core, app)]:
        (work / path.name).write_text(text, encoding="utf-8")
    overlay = work / "overlay.json"
    overlay.write_text(json.dumps({"Replace": {
        str(path): str(work / path.name) for path in (original, core)
    }}), encoding="utf-8")
    system = platform.system()
    binary = work / ("drop-test.exe" if system == "Windows" else "drop-test")
    tags = "production,gtk3" if system == "Linux" else "production"
    subprocess.run(["go", "build", "-trimpath", "-tags", tags, "-overlay", str(overlay),
                    "-o", str(binary), "."], cwd=root, check=True)
    env = dict(os.environ, FTE_TEST_FILE=str(file), FTE_TEST_FOLDER=str(folder),
               FTE_TEST_DATA=str(config), WEBKIT_DISABLE_DMABUF_RENDERER="1")
    env.pop("FRONTEND_DEVSERVER_URL", None)
    subprocess.run([str(binary)], cwd=work, env=env, timeout=70, check=True)
    if not (work / "test.passed").exists():
        raise SystemExit("La ventana se cerró antes de completar la prueba")
    print("PASS native Wails drop, SSE, LAN, delayed Cloudflare, manual switch to Pinggy, token rotation, QR and stop")
