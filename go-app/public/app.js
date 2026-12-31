/* ==========================================================================
   File Transfer Easy — página pública de descarga
   Sin dependencias. Habla con el servidor público por fetch.
   ========================================================================== */

(function () {
  "use strict";

  var tr = window.fteText || function (text) { return text; };
  var locale = document.documentElement.lang || 'es';

  /* ------------------------------------------------------------- base --- */

  // El literal se parte para que una sustitución global en los assets no lo toque.
  var PLACEHOLDER = "__FTE" + "_BASE__";

  function resolveBase() {
    var raw = typeof window.__FTE_BASE__ === "string" ? window.__FTE_BASE__ : "";
    if (!raw || raw === PLACEHOLDER) {
      // Reserva para desarrollo local: deducimos la base de la propia URL.
      raw = window.location.pathname.replace(/\/index\.html$/, "");
    }
    return raw.replace(/\/+$/, "");
  }

  var BASE = resolveBase();
  var MANIFEST_URL = BASE + "/api/manifest";
  var PING_URL = BASE + "/ping";
  var ZIP_URL = BASE + "/zip";

  var POLL_MS = 5000;
  var PING_MS = 10000;
  var FLASH_MS = 1800;

  /* ------------------------------------------------------------ iconos --- */

  function svg(paths) {
    return '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" ' +
      'stroke-linecap="round" stroke-linejoin="round" focusable="false" aria-hidden="true">' +
      paths + "</svg>";
  }

  var ICONS = {
    close: svg('<path d="M6 6l12 12M6 18 18 6"/>'),
    lock: svg('<rect x="5" y="10" width="14" height="11" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3"/>'),
    download: svg('<path d="M12 3.7v10.5"/><path d="m7.9 10.1 4.1 4.1 4.1-4.1"/>' +
      '<path d="M4.8 16.4v1.8a2.1 2.1 0 0 0 2.1 2.1h10.2a2.1 2.1 0 0 0 2.1-2.1v-1.8"/>'),
    check: svg('<path d="m5.4 12.4 4.3 4.3 8.9-9"/>'),
    file: svg('<path d="M6.6 3.6h6.9L19 9.1v11.3H6.6z"/><path d="M13.5 3.6v5.5H19"/>'),
    folder: svg('<path d="M3.6 7.1a2 2 0 0 1 2-2h3.2l2 2.2h7.6a2 2 0 0 1 2 2v7.6a2 2 0 0 1-2 2H5.6a2 2 0 0 1-2-2z"/>'),
    chevron: svg('<path d="m9.6 5.9 6.1 6.1-6.1 6.1"/>'),
    clock: svg('<circle cx="12" cy="12" r="8.3"/><path d="M12 7.5V12l3.1 1.9"/>'),
    inbox: svg('<path d="M3.7 13.5 6.3 5.9a2 2 0 0 1 1.9-1.4h7.6a2 2 0 0 1 1.9 1.4l2.6 7.6"/>' +
      '<path d="M3.7 13.5h4.2l1.2 2.5h5.8l1.2-2.5h4.2v4.3a2 2 0 0 1-2 2H5.7a2 2 0 0 1-2-2z"/>'),
    retry: svg('<path d="M20.1 12a8.1 8.1 0 1 1-2.4-5.7"/><path d="M20.4 4.2v4.3h-4.3"/>')
  };

  /* ------------------------------------------------------------ utils --- */

  function el(tag, cls, text) {
    var n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text != null) n.textContent = text;
    return n;
  }

  function icon(name, cls) {
    var s = el("span", cls || "ic");
    s.setAttribute("aria-hidden", "true");
    s.innerHTML = ICONS[name] || "";
    return s;
  }

  function plural(n, one, many) {
    return n === 1 ? one : many;
  }

  function joinDot(parts) {
    var out = [];
    for (var i = 0; i < parts.length; i++) {
      var p = parts[i];
      if (typeof p === "string" && p.trim() !== "") out.push(p.trim());
    }
    return out.join(" · ");
  }

  function bytesText(n) {
    if (typeof n !== "number" || !isFinite(n) || n <= 0) return "0 B";
    var units = ["B", "KB", "MB", "GB", "TB"];
    var i = 0;
    var v = n;
    while (v >= 1024 && i < units.length - 1) { v /= 1024; i++; }
    return v.toLocaleString(locale, { maximumFractionDigits: 2 }) + " " + units[i];
  }

  function filesText(n) {
    return n + " " + plural(n, tr("archivo"), tr("archivos"));
  }

  /* ---------------------------------------------------------- el árbol --- */

  var stage = document.getElementById("stage");
  var summaryEl = document.getElementById("summary");
  var hintEl = document.getElementById("hint");
  var ctaEl = document.getElementById("cta");
  var zipLink = document.getElementById("zipLink");
  var zipLabel = document.getElementById("zip-label");
  var zipCount = 0;
  var hasLockedFiles = false;
  var headBody = document.getElementById("headBody");
  var searchBar = document.getElementById("search-bar");
  var searchInput = document.getElementById("file-search");
  var searchResult = document.getElementById("search-result");
  var uploadSection = document.getElementById("upload-section");
  var uploadJump = document.getElementById("upload-jump");
  var uploadInput = document.getElementById("upload-files");
  var uploadProgress = document.getElementById("upload-progress");
  var uploadStatus = document.getElementById("upload-status");

  zipLink.href = ZIP_URL;

  /* ----------------------------------------------------------- estado --- */

  var mode = "loading";
  var lastSignature = "";
  var pollTimer = null;
  var pingTimer = null;
  var stopped = false;         // true cuando el enlace ha caducado
  var inFlight = false;

  function setStage(node) {
    stage.textContent = "";
    stage.appendChild(node);
  }

  function setBusy(busy) {
    stage.setAttribute("aria-busy", busy ? "true" : "false");
  }

  function showHint(on) {
    if (on) hintEl.removeAttribute("hidden");
    else hintEl.setAttribute("hidden", "");
  }

  /* ------------------------------------------------------ construcción --- */

  function extTile(ext, isFolder) {
    var tile = el("span", "tile");
    tile.setAttribute("aria-hidden", "true");
    if (isFolder) {
      tile.className = "tile tile-folder";
      tile.appendChild(icon("folder"));
      return tile;
    }
    var e = (ext || "").replace(/^\./, "").trim().toUpperCase();
    if (!e) {
      tile.appendChild(icon("file"));
      return tile;
    }
    if (/^(DOCX?|ODT|RTF|TXT|MD)$/.test(e)) tile.classList.add("tile-doc");
    if (/^(PDF|PPTX?|KEY)$/.test(e)) tile.classList.add("tile-print");
    if (/^(JPE?G|PNG|HEIC|GIF|SVG|WEBP|TIFF?|AVIF|MP[34]|MOV|WEBM|WAV|AVI|MKV)$/.test(e)) tile.classList.add("tile-media");
    if (/^(XLSX?|CSV|ODS|NUMBERS)$/.test(e)) tile.classList.add("tile-sheet");
    if (/^(ZIP|RAR|7Z|GZ|TAR|XZ|DMG)$/.test(e)) tile.classList.add("tile-zip");
    tile.textContent = e.slice(0, 4);
    tile.setAttribute("data-len", String(tile.textContent.length));
    return tile;
  }

  function searchable(value) {
    return value.normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase();
  }

  function fileRow(f) {
    var name = f.name || tr("Archivo");
    var li = el("li", "row");

    var relativePath = f.relativePath || name;
    li.dataset.file = f.id;
    li.searchKey = searchable((f.folder ? f.folder + "/" : "") + relativePath);
    li.appendChild(extTile(f.ext, false));

    var txt = el("span", "row-text");
    var nameEl = el("span", "row-name", name);
    if (relativePath !== name && relativePath.endsWith("/" + name)) {
      var path = el("span", "row-path", relativePath.slice(0, -name.length));
      nameEl.insertBefore(path, nameEl.firstChild);
    }
    nameEl.title = relativePath;
    txt.appendChild(nameEl);
    var modified = f.modifiedText;
    if (f.modifiedDate) {
      modified = new Date(f.modifiedDate + "T12:00:00").toLocaleDateString(locale, {day:"numeric", month:"short", year:"numeric"});
    }
    var meta = el("span", "row-meta", joinDot([bytesText(f.size), modified]));
    if (f.protected && !f.locked) meta.appendChild(el("span", "locked-badge", " · Desbloqueado"));
    txt.appendChild(meta);
    txt.appendChild(el("span", "row-flash", tr("Descarga iniciada")));
    li.appendChild(txt);

    if (f.locked) {
      var unlock = el("button", "unlock-button");
      unlock.type = "button";
      unlock.appendChild(icon("lock"));
      unlock.appendChild(el("span", "dl-label", tr("Desbloquear")));
      unlock.setAttribute("aria-label", tr("Desbloquear ") + relativePath);
      unlock.addEventListener("click", function () { openUnlock(f); });
      li.appendChild(unlock); return li;
    }
    var a = el("a", "icon-btn");
    a.href = BASE + "/download/" + encodeURIComponent(f.id);
    a.setAttribute("download", name);
    a.setAttribute("data-dl", "");
    a.setAttribute("data-id", String(f.id));
    a.setAttribute("aria-label", tr("Descargar ") + relativePath);
    a.appendChild(icon("download", "ic ic-dl"));
    a.appendChild(icon("check", "ic ic-ok"));
    a.appendChild(el("span", "dl-label", tr("Descargar")));
    li.appendChild(a);

    return li;
  }

  function rowsList(files) {
    var ul = el("ul", "rows");
    for (var i = 0; i < files.length; i++) ul.appendChild(fileRow(files[i]));
    return ul;
  }

  function folderGroup(group, open) {
    var details = el("details", "group folder");
    details.dataset.folder = group.key;
    details.open = open;
    var heading = el("summary", "folder-head");
    heading.appendChild(extTile("", true));
    var text = el("span", "row-text");
    text.appendChild(el("span", "folder-name", group.name));
    text.appendChild(el("span", "folder-meta", joinDot([filesText(group.files.length), group.sizeText])));
    heading.appendChild(text);
    heading.appendChild(icon("chevron", "ic chev"));
    details.appendChild(heading);
    if (group.files.length) details.appendChild(rowsList(group.files));
    else details.appendChild(el("p", "folder-note", tr("Esta carpeta está vacía.")));
    return details;
  }

  function buildGroups(data) {
    var loose = [], groups = new Map(), keysByName = new Map();
    function bucket(key, name) {
      if (!groups.has(key)) groups.set(key, {key: key, name: name, files: [], bytes: 0});
      return groups.get(key);
    }
    // El ID de la carpeta es independiente de quién protege el archivo.
    (data.folders || []).forEach(function (folder) {
      var key = folder.id || folder.name;
      keysByName.set(folder.name, key);
      bucket(key, folder.name);
    });
    (data.files || []).forEach(function (file) {
      if (!file.folder) { loose.push(file); return; }
      var group = bucket(file.folderId || keysByName.get(file.folder) || file.folder, file.folder);
      group.files.push(file);
      group.bytes += file.size;
    });
    groups.forEach(function (group) {
      group.sizeText = bytesText(group.bytes);
    });
    return {loose: loose, groups: groups};
  }

  // Filtrar sin destruir los controles ni olvidar qué carpetas se habían cerrado.
  function filterFiles() {
    var key = searchable((searchInput.value || "").trim());
    var count = 0;
    stage.querySelectorAll(".group").forEach(function (group) {
      var matches = 0;
      group.querySelectorAll(".row").forEach(function (row) {
        row.hidden = !row.searchKey.includes(key);
        if (!row.hidden) matches++;
      });
      count += matches;
      group.hidden = !!key && matches === 0;
      if (!group.dataset.folder) return;
      if (key) {
        if (group.previousOpen == null) group.previousOpen = group.open;
        group.open = true;
      } else if (group.previousOpen != null) {
        group.open = group.previousOpen;
        delete group.previousOpen;
      }
    });
    searchResult.textContent = key && count ? filesText(count) : "";
    document.getElementById("no-results").hidden = !key || count !== 0;
    // La búsqueda no cambia el contenido del ZIP.
    zipLabel.textContent = key || hasLockedFiles ? tr("Descargar ") + zipCount + tr(" en ZIP") : tr("Descargar todo (ZIP)");
    zipLink.title = key ? tr("El ZIP incluye todos los archivos disponibles, sin filtrar") :
      hasLockedFiles ? tr("El ZIP solo incluye los archivos desbloqueados") : "";
  }
  searchInput.addEventListener("input", filterFiles);

  function clearSearch() {
    searchBar.hidden = true;
    searchInput.value = "";
  }

  /* ----------------------------------------------------------- estados --- */

  function panel(opts) {
    var p = el("section", "panel");
    p.setAttribute("role", "status");
    p.appendChild(icon(opts.icon, "panel-icon"));
    p.appendChild(el("h2", null, opts.title));
    if (opts.text) p.appendChild(el("p", null, opts.text));
    return p;
  }

  function renderFiles(data) {
    var files = data.files || [];
    var count = files.length;
    if (unlockTarget && !files.some(function (file) {
      return file.id === unlockTarget.id && file.locked && file.ownerId === unlockTarget.ownerId;
    })) closeUnlock();
    zipCount = files.filter(function (file) { return !file.locked; }).length;
    var locked = count - zipCount;
    hasLockedFiles = locked > 0;
    var summary = joinDot([filesText(count), data.totals && bytesText(data.totals.bytes)]);
    if (locked) summary += " · " + locked + tr(" con contraseña");
    summaryEl.textContent = summary;
    ctaEl.hidden = !zipCount;
    uploadJump.hidden = uploadSection.hidden || !count;
    headBody.hidden = false;
    if (!count) {
      clearSearch();
      summaryEl.textContent = publicOptions.uploadsEnabled ? tr("Todavía no hay archivos para descargar.") : "";
      if (publicOptions.uploadsEnabled) stage.textContent = "";
      else setStage(panel({
        icon: "inbox", title: tr("Todavía no hay archivos"),
        text: tr("Los archivos aparecerán aquí cuando el remitente los añada.")
      }));
      setBusy(false);
      mode = "empty";
      return;
    }

    var active = document.activeElement;
    var current = active && active.closest(".row");
    var activeFolder = active && active.closest(".folder-head");
    var open = new Map();
    stage.querySelectorAll(".folder").forEach(function (group) {
      open.set(group.dataset.folder, group.previousOpen == null ? group.open : group.previousOpen);
    });
    var built = buildGroups(data);
    var list = el("div", "list");
    if (built.loose.length) {
      var group = el("div", "group");
      group.appendChild(rowsList(built.loose));
      list.appendChild(group);
    }
    built.groups.forEach(function (group) {
      list.appendChild(folderGroup(group, open.get(group.key) !== false));
    });
    var noResults = el("p", "no-results", tr("No hay archivos que coincidan con tu búsqueda."));
    noResults.setAttribute("id", "no-results");
    noResults.setAttribute("role", "status");
    list.appendChild(noResults);
    setStage(list);
    searchBar.hidden = count < 8 && !searchInput.value;
    filterFiles();
    if (current) stage.querySelectorAll(".row").forEach(function (row) {
      if (row.dataset.file === current.dataset.file) (row.querySelector("a") || row.querySelector("button")).focus({preventScroll: true});
    });
    if (activeFolder) stage.querySelectorAll(".folder").forEach(function (folder) {
      if (folder.dataset.folder === activeFolder.parentNode.dataset.folder) folder.querySelector("summary").focus({preventScroll: true});
    });
    setBusy(false);
    mode = "files";
  }

  function hideFiles() {
    clearSearch();
    ctaEl.hidden = uploadSection.hidden = uploadJump.hidden = true;
    if (unlockTarget) closeUnlock();
    resetUploads();
    showMessage("");
  }

  function renderExpired() {
    if (mode === "expired") return;
    stopTimers();
    stopped = true;
    lastSignature = "";

    headBody.setAttribute("hidden", "");
    hideFiles();

    setStage(panel({
      icon: "clock",
      title: tr("Enlace no disponible"),
      text: tr("El remitente ha dejado de compartir. Solicita un enlace nuevo.")
    }));
    setBusy(false);
    showHint(false);
    document.title = tr("Enlace no disponible · File Transfer Easy");
    mode = "expired";
  }

  function renderError(message) {
    hideFiles();
    headBody.hidden = true;

    var p = panel({
      icon: "retry",
      title: tr("No se ha podido conectar"),
      text: errorText(message || tr("Comprueba tu conexión e inténtalo de nuevo."))
    });

    var btn = el("button", "btn btn-secondary");
    btn.type = "button";
    btn.appendChild(icon("retry", "ic ic-20"));
    btn.appendChild(el("span", null, tr("Reintentar")));
    btn.addEventListener("click", function () {
      btn.disabled = true;
      renderLoading();
      load(true);
    });
    p.appendChild(btn);

    setStage(p);
    setBusy(false);
    mode = "error";
  }

  function renderLoading() {
    var card = el("div", "group");
    var ul = el("ul", "rows");
    var widths = [["w-58", "w-30"], ["w-72", "w-24"], ["w-44", "w-34"],
      ["w-64", "w-24"], ["w-50", "w-30"]];
    for (var i = 0; i < widths.length; i++) {
      var li = el("li", "row");
      li.appendChild(el("span", "sk sk-tile"));
      var txt = el("span", "row-text");
      txt.appendChild(el("span", "sk sk-line " + widths[i][0]));
      txt.appendChild(el("span", "sk sk-line sk-line-sm " + widths[i][1]));
      li.appendChild(txt);
      li.appendChild(el("span", "sk sk-btn"));
      ul.appendChild(li);
    }
    card.appendChild(ul);
    setStage(card);
    setBusy(true);
    showHint(false);
    mode = "loading";
  }

  var accessState = null, lastGate = '', publicOptions = {}, customError = '';
  var unlockTarget = null, unlockReturnFocus = null, selectedUploads = [], uploadRequest = null;

  var messageTimer;
  function showMessage(message, error) {
    clearTimeout(messageTimer);
    var node = document.getElementById("action-message");
    document.getElementById("action-text").textContent = message || "";
    node.hidden = !message;
    node.classList.toggle("is-error", !!error);
    if (message && !error) messageTimer = setTimeout(function () { showMessage(""); }, 3200);
  }
  document.getElementById("action-close").addEventListener("click", function () { showMessage(""); });
  function reason(data, fallback) { return data && tr(data.error || data.message) || fallback; }

  function requestJSON(url, options) {
    options = options || {};
    options.credentials = "same-origin";
    options.cache = "no-store";
    // Una petición colgada no debe detener las actualizaciones de la página.
    var timeout;
    if (typeof AbortController === "function") {
      var controller = new AbortController();
      options.signal = controller.signal;
      timeout = setTimeout(function () { controller.abort(); }, 30000);
    }
    return fetch(url, options).then(function (response) {
      return response.json().catch(function () { return {}; }).then(function (data) {
        return {ok: response.ok, code: response.status, data: data || {}};
      });
    }).catch(function () {
      throw new Error(tr("No se pudo conectar con el remitente. Comprueba tu conexión e inténtalo de nuevo."));
    }).finally(function () { clearTimeout(timeout); });
  }

  function postJSON(url, data) {
    return requestJSON(url, {
      method: "POST",
      headers: {"Content-Type": "application/json"},
      body: JSON.stringify(data || {})
    });
  }

  function applyPublicOptions(data) {
    var options = data.settings || data;
    var theme = options.theme || data.theme || "light";
    document.documentElement.setAttribute("data-theme", theme === "dark" ? "dark" : "light");
    var title = options.pageTitle || data.title;
    if (!title || title === "Archivos compartidos") title = tr("Archivos compartidos");
    document.getElementById("page-title").textContent = title;
    document.title = title + " · File Transfer Easy";
    customError = options.errorMessage || "";
    publicOptions.uploadsEnabled = options.uploadsEnabled === true || data.uploadsEnabled === true;
    var previousMax = publicOptions.maxUploadMB;
    publicOptions.maxUploadMB = Number(options.maxUploadMB || data.maxUploadMB) || 100;
    var enabled = accessState && accessState.status === "allowed" && publicOptions.uploadsEnabled;
    if (!enabled && !uploadSection.hidden) {
      var hadSelection = selectedUploads.length > 0;
      resetUploads();
      if (hadSelection) showMessage(tr("El remitente ha desactivado el envío de archivos."), true);
    } else if (previousMax !== publicOptions.maxUploadMB && selectedUploads.length && !uploadRequest) {
      paintUploads();
    }
    uploadSection.hidden = !enabled;
    document.getElementById("upload-limit").textContent = tr("Hasta ") + publicOptions.maxUploadMB + tr(" MB por envío.");
  }
  function errorText(message) {
    return customError && message.indexOf(customError) < 0 ? message + "\n" + customError : message;
  }

  var gateTitles = {
    password: tr("Acceso con contraseña"),
    pending: tr("Esperando autorización"),
    denied: tr("Acceso rechazado"),
    blocked: tr("Acceso bloqueado")
  };
  var gateMessages = {
    password: tr("Introduce la contraseña que te ha dado el remitente."),
    pending: tr("El remitente ha recibido tu solicitud. La página se abrirá en cuanto la acepte."),
    denied: tr("El remitente ha rechazado tu solicitud."),
    blocked: tr("El remitente ha bloqueado el acceso desde este dispositivo.")
  };

  function renderGate(data, visitorName) {
    accessState = data;
    applyPublicOptions(data);
    showHint(false);
    headBody.hidden = true;
    var signature = [data.status, data.message, data.requestId].join("|");
    if (lastGate === signature) {
      stage.querySelector(".gate-title").textContent = document.getElementById("page-title").textContent;
      return;
    }
    hideFiles();
    lastGate = signature;
    lastSignature = "";
    var gate = el("section", "gate");
    gate.appendChild(icon(data.status === "pending" ? "clock" : "lock", "panel-icon"));
    gate.appendChild(el("h1", "gate-title", document.getElementById("page-title").textContent));
    var title = el("h2", "", gateTitles[data.status] || tr("Acceso no disponible"));
    title.setAttribute("aria-live", "polite");
    gate.appendChild(title);
    gate.appendChild(el("p", "", tr(data.error) || gateMessages[data.status] || tr(data.message)));
    if (data.status === "password" || data.status === "pending") {
      gate.appendChild(accessForm(data.status, visitorName));
    } else {
      var retry = el("button", "btn btn-secondary", tr("Comprobar acceso"));
      retry.type = "button";
      retry.addEventListener("click", function () { load(true); });
      gate.appendChild(retry);
    }
    setStage(gate);
    setBusy(false);
    mode = data.status;
  }

  function accessForm(status, visitorName) {
    var form = el("form"), password;
    if (status === "password") {
      var passwordLabel = el("label", "", tr("Contraseña"));
      password = el("input");
      password.type = "password";
      password.autocomplete = "current-password";
      password.required = true;
      passwordLabel.appendChild(password);
      form.appendChild(passwordLabel);
    }
    var nameLabel = el("label", "", password ? tr("Tu nombre (opcional)") : tr("Tu nombre"));
    var name = el("input");
    name.type = "text";
    name.autocomplete = "nickname";
    name.maxLength = 80;
    name.required = !password;
    name.value = visitorName || "";
    nameLabel.appendChild(name);
    form.appendChild(nameLabel);
    var error = el("p", "form-error");
    error.hidden = true;
    error.setAttribute("role", "alert");
    form.appendChild(error);
    var submit = el("button", "btn btn-primary", password ? tr("Continuar") : tr("Actualizar nombre"));
    submit.type = "submit";
    form.appendChild(submit);
    name.addEventListener("input", function () {
      if (!password) submit.textContent = tr("Actualizar nombre");
    });
    function report(message) {
      error.textContent = errorText(message);
      error.hidden = false;
    }
    form.addEventListener("submit", function (event) {
      event.preventDefault();
      if (submit.disabled) return;
      var body = {name: name.value.trim()};
      if (password) body.password = password.value;
      else if (!body.name) { report(tr("Escribe tu nombre.")); return; }
      submit.disabled = true;
      error.hidden = true;
      postJSON(BASE + "/api/access", body).then(function (result) {
        if (stopped || !stage.contains(form)) return;
        submit.disabled = false;
        if (result.code === 410) { renderExpired(); return; }
        var decision = result.data.status;
        if (!result.ok || !decision || decision === "password") {
          report(reason(result.data, tr("No se pudo comprobar el acceso (HTTP ") + result.code + ")."));
        } else if (decision === "allowed") {
          load(true);
        } else if (decision === "pending" && !password) {
          submit.textContent = tr("Nombre actualizado");
        } else {
          renderGate(result.data, body.name);
        }
      }).catch(function () {
        submit.disabled = false;
        report(tr("No se pudo conectar con el remitente."));
      });
    });
    return form;
  }

  var unlockDialog = document.getElementById("unlock-dialog");
  var unlockPassword = document.getElementById("unlock-password");
  var unlockSubmit = document.getElementById("unlock-submit");
  var unlockError = document.getElementById("unlock-error");

  function openUnlock(file) {
    unlockTarget = file;
    unlockReturnFocus = document.activeElement;
    var kind = file.protectionKind || (file.folder ? "folder" : "file");
    document.getElementById("unlock-title").textContent = kind === "folder" ? tr("Desbloquear carpeta") : tr("Desbloquear archivo");
    document.getElementById("unlock-name").textContent = file.protectionName || (kind === "folder" ? file.folder || file.name : file.name);
    unlockPassword.value = "";
    unlockError.hidden = true;
    unlockSubmit.disabled = false;
    if (unlockDialog.showModal) unlockDialog.showModal();
    else unlockDialog.setAttribute("open", "");
    unlockPassword.focus();
  }
  function closeUnlock() {
    unlockPassword.value = "";
    unlockTarget = null;
    if (unlockDialog.close) unlockDialog.close();
    else unlockDialog.removeAttribute("open");
    if (unlockReturnFocus) unlockReturnFocus.focus();
  }
  unlockDialog.addEventListener("cancel", function (event) {
    event.preventDefault();
    closeUnlock();
  });
  document.getElementById("unlock-cancel").addEventListener("click", closeUnlock);
  document.getElementById("unlock-form").addEventListener("submit", function (event) {
    event.preventDefault();
    if (!unlockTarget || unlockSubmit.disabled) return;
    var target = unlockTarget;
    unlockSubmit.disabled = true;
    unlockError.hidden = true;
    function report(message) {
      if (target !== unlockTarget) return;
      unlockSubmit.disabled = false;
      unlockError.textContent = errorText(message);
      unlockError.hidden = false;
      unlockPassword.focus();
    }
    postJSON(BASE + "/api/unlock", {id: target.id, password: unlockPassword.value}).then(function (result) {
      if (result.ok && result.data.ok === true) {
        if (target === unlockTarget) closeUnlock();
        load(true);
      } else {
        report(reason(result.data, tr("No se pudo desbloquear el archivo (HTTP ") + result.code + ")."));
        if (result.data.status || result.code === 410) load(true);
      }
    }).catch(function () { report(tr("No se pudo conectar con el remitente.")); });
  });

  /* ------------------------------------------------------------- envíos --- */

  function uploadFeedback(message, kind) {
    uploadStatus.textContent = message;
    uploadStatus.className = kind ? "is-" + kind : "";
  }

  function resetUploads() {
    if (uploadRequest) uploadRequest.abort();
    selectedUploads = [];
    uploadInput.value = "";
    paintUploads();
  }

  function paintUploads() {
    var list = document.getElementById("upload-selection");
    list.textContent = "";
    uploadInput.disabled = !!uploadRequest;
    // Switching languages reloads the document. Preserve a queued transfer.
    document.getElementById("visitor-language").disabled = !!uploadRequest || !!selectedUploads.length;
    uploadProgress.hidden = !uploadRequest;
    var total = 0;
    selectedUploads.forEach(function (file, index) {
      total += file.size;
      var row = el("li");
      row.appendChild(el("span", "", file.name));
      row.appendChild(el("small", "", bytesText(file.size)));
      var remove = el("button");
      remove.type = "button";
      remove.appendChild(icon("close"));
      remove.setAttribute("aria-label", tr("Quitar ") + file.name);
      remove.disabled = !!uploadRequest;
      remove.addEventListener("click", function () {
        selectedUploads.splice(index, 1);
        paintUploads();
        var buttons = list.querySelectorAll("button");
        (buttons[index] || buttons[index - 1] || uploadInput).focus();
      });
      row.appendChild(remove);
      list.appendChild(row);
    });
    var tooLarge = total > publicOptions.maxUploadMB * 1024 * 1024;
    document.getElementById("upload-total").textContent = filesText(selectedUploads.length) + " · " + bytesText(total);
    document.getElementById("upload-actions").hidden = !selectedUploads.length;
    document.getElementById("upload-start").disabled = !!uploadRequest || !selectedUploads.length || tooLarge;
    document.getElementById("upload-cancel").hidden = !uploadRequest;
    if (tooLarge) uploadFeedback(tr("El envío supera los ") + publicOptions.maxUploadMB + tr(" MB. Quita archivos para continuar."), "error");
    else if (!uploadRequest) uploadFeedback("");
  }

  function queueFiles(files) {
    if (uploadRequest || uploadSection.hidden || !files.length) return;
    showMessage("");
    if (selectedUploads.length + files.length > 64) {
      uploadFeedback(tr("No se han añadido los archivos. El máximo por envío es de 64 archivos."), "error");
      return;
    }
    selectedUploads = selectedUploads.concat(Array.from(files));
    paintUploads();
  }

  uploadInput.addEventListener("change", function () {
    queueFiles(this.files);
    this.value = "";
  });

  // Evitar que soltar un archivo fuera del área sustituya la página.
  ["dragover", "drop"].forEach(function (type) {
    document.addEventListener(type, function (event) {
      if (!event.dataTransfer || !Array.from(event.dataTransfer.types).includes("Files")) return;
      event.preventDefault();
      var over = !uploadSection.hidden && !uploadRequest && uploadSection.contains(event.target);
      uploadSection.classList.toggle("is-over", over && type === "dragover");
      if (type === "dragover") {
        event.dataTransfer.dropEffect = over ? "copy" : "none";
        return;
      }
      if (!over) return;
      var hasDirectory = Array.from(event.dataTransfer.items || []).some(function (item) {
        var entry = item.webkitGetAsEntry && item.webkitGetAsEntry();
        return entry && entry.isDirectory;
      });
      if (hasDirectory) uploadFeedback(tr("Solo se admiten archivos. Comprime las carpetas en ZIP antes de añadirlas."), "error");
      else queueFiles(event.dataTransfer.files);
    });
  });
  uploadSection.addEventListener("dragleave", function (event) {
    if (!uploadSection.contains(event.relatedTarget)) uploadSection.classList.remove("is-over");
  });

  document.getElementById("upload-cancel").addEventListener("click", function () {
    if (uploadRequest) uploadRequest.abort();
  });
  document.getElementById("upload-start").addEventListener("click", function () {
    if (this.disabled || uploadSection.hidden || uploadRequest || !selectedUploads.length) return;
    var payload = new FormData();
    selectedUploads.forEach(function (file) { payload.append("files", file, file.name); });
    var xhr = new XMLHttpRequest();
    uploadRequest = xhr;
    uploadProgress.value = 0;
    uploadFeedback(tr("Enviando…"));
    paintUploads();
    xhr.open("POST", BASE + "/upload");
    xhr.withCredentials = true;
    xhr.upload.addEventListener("progress", function (event) {
      if (!event.lengthComputable) return;
      uploadProgress.value = Math.floor(event.loaded / event.total * 100);
      uploadFeedback(uploadProgress.value === 100 ? tr("Guardando…") : tr("Enviando… ") + uploadProgress.value + "%");
    });
    function finish(message, kind) {
      uploadRequest = null;
      paintUploads();
      uploadFeedback(message, kind);
    }
    xhr.addEventListener("load", function () {
      var data;
      try { data = JSON.parse(xhr.responseText); } catch (e) { data = null; }
      if (xhr.status >= 200 && xhr.status < 300 && data && data.ok === true) {
        var count = selectedUploads.length;
        selectedUploads = [];
        finish(tr("Envío completado"), "success");
        // Al actualizar la lista, la confirmación puede quedar fuera de la vista.
        showMessage(count + " " + plural(count, tr("archivo enviado"), tr("archivos enviados")));
        load(true);
      } else {
        finish(errorText(reason(data, tr("No se completó el envío (HTTP ") + xhr.status + ").")), "error");
        if ([401, 403, 410].includes(xhr.status)) load(true);
      }
    });
    xhr.addEventListener("error", function () { finish(tr("Se ha interrumpido la conexión. Puedes volver a intentarlo."), "error"); });
    xhr.addEventListener("abort", function () { finish(tr("Envío cancelado")); });
    xhr.send(payload);
  });

  /* ------------------------------------------------------------- datos --- */

  var reloadQueued = false;

  function load(force) {
    if (stopped) return;
    if (inFlight) {
      // Una acción terminada durante un sondeo necesita una lectura posterior.
      if (force) reloadQueued = true;
      return;
    }
    inFlight = true;
    requestJSON(BASE + "/api/access").then(function (result) {
      if (stopped || reloadQueued) return;
      if (result.code === 410 || result.code === 404) { renderExpired(); return; }
      var data = result.data;
      if (gateTitles[data.status]) { renderGate(data); return; }
      if (!result.ok || data.status !== "allowed") {
        throw new Error(reason(data, tr("No se pudo comprobar el acceso (HTTP ") + result.code + ")."));
      }
      accessState = data;
      lastGate = "";
      return requestJSON(MANIFEST_URL).then(function (response) {
        if (stopped || reloadQueued) return;
        var manifest = response.data;
        if (response.code === 410 || response.code === 404 || manifest.expired) { renderExpired(); return; }
        if (gateTitles[manifest.status]) {
          renderGate(Object.assign({}, data, manifest));
          return;
        }
        if (!response.ok || !Array.isArray(manifest.files)) {
          throw new Error(reason(manifest, tr("No se pudo cargar la lista (HTTP ") + response.code + ")."));
        }
        showHint(false);
        var signature = JSON.stringify(manifest);
        if (!force && signature === lastSignature && (mode === "files" || mode === "empty")) return;
        applyPublicOptions(manifest);
        renderFiles(manifest);
        lastSignature = signature;
      });
    }).catch(function (error) {
      if (stopped || reloadQueued) return;
      if (mode === "loading" || mode === "error") renderError(error.message);
      else showHint(true);
    }).finally(function () {
      inFlight = false;
      if (reloadQueued) {
        reloadQueued = false;
        load(true);
      }
    });
  }

  function ping() {
    if (stopped || !accessState || accessState.status !== "allowed") return;
    fetch(PING_URL, {
      method: "POST",
      cache: "no-store",
      credentials: "same-origin",
      headers: { "Content-Type": "application/json" },
      body: "{}",
      keepalive: true
    }).then(function (res) {
      if (res && res.status === 410) renderExpired();
    }).catch(function () { /* fire and forget */ });
  }

  /* ----------------------------------------------------------- timers --- */

  function startTimers() {
    stopTimers();
    if (stopped) return;
    pollTimer = window.setInterval(function () {
      if (document.visibilityState === "visible") load(false);
    }, POLL_MS);
    pingTimer = window.setInterval(function () {
      if (document.visibilityState === "visible") ping();
    }, PING_MS);
  }

  function stopTimers() {
    if (pollTimer) { window.clearInterval(pollTimer); pollTimer = null; }
    if (pingTimer) { window.clearInterval(pingTimer); pingTimer = null; }
  }

  document.addEventListener("visibilitychange", function () {
    if (stopped) return;
    if (document.visibilityState === "visible") {
      load(false);
      ping();
    }
  });

  /* ------------------------------------------- feedback en la descarga --- */

  function flash(row) {
    if (!row) return;
    row.classList.add("is-dl");
    if (row._fteTimer) window.clearTimeout(row._fteTimer);
    row._fteTimer = window.setTimeout(function () {
      row.classList.remove("is-dl");
      row._fteTimer = null;
    }, FLASH_MS);
  }

  function beginDownload(link, checkURL, row) {
    if (link.dataset.downloadBusy) return;
    link.dataset.downloadBusy = "true";
    link.setAttribute("aria-busy", "true");
    showMessage("");
    requestJSON(checkURL).then(function (result) {
      if (stopped || accessState.status !== "allowed") return;
      if (!result.ok || result.data.ok !== true) {
        showMessage(errorText(reason(result.data, tr("No se pudo iniciar la descarga (HTTP ") + result.code + ").")), true);
        if ([401, 403, 404, 409, 410].includes(result.code)) load(true);
        return;
      }
      // El navegador gestiona el flujo sin mantener un Blob entero en memoria.
      // El servidor vuelve a validar el acceso al iniciar la descarga.
      var download = el("a");
      var url = result.data.url;
      download.href = typeof url === "string" && url.startsWith(BASE + "/") ? url : link.href;
      download.setAttribute("download", link.getAttribute("download") || "");
      download.hidden = true;
      document.body.appendChild(download);
      download.click();
      document.body.removeChild(download);
      if (row) flash(row);
      else showMessage(tr("Descarga del ZIP iniciada"));
    }).catch(function (error) {
      showMessage(errorText(error.message || tr("No se pudo comprobar la descarga.")), true);
    }).finally(function () {
      delete link.dataset.downloadBusy;
      link.removeAttribute("aria-busy");
    });
  }

  stage.addEventListener("click", function (event) {
    var link = event.target.closest("a[data-dl]");
    if (!link) return;
    event.preventDefault();
    beginDownload(link, BASE + "/api/download/" + encodeURIComponent(link.dataset.id), link.closest(".row"));
  });
  zipLink.addEventListener("click", function (event) {
    event.preventDefault();
    beginDownload(zipLink, BASE + "/api/zip");
  });

  /* ------------------------------------------------------------ arranque --- */

  renderLoading();
  load(true);
  ping();
  startTimers();
})();
