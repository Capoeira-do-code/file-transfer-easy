/* ============================================================================
 *  File Transfer Easy — desktop window
 *  Plain JS with the native Wails bridge for file drops and title-bar drag.
 *  State arrives over SSE. Commands use POST. Rendering diffs by id and
 *  reuses DOM nodes so progress bars keep animating and hover state survives.
 * ========================================================================== */
(function () {
  'use strict';

  var tr = window.fteText || function (text) { return text; };
  var locale = document.documentElement.lang || 'es';

  var TOKEN = String(window.__FTE_TOKEN__ || '');
  var SVGNS = 'http://www.w3.org/2000/svg';

  /* ------------------------------------------------------------------ *
   *  helpers
   * ------------------------------------------------------------------ */

  function $(sel, root) { return (root || document).querySelector(sel); }

  function el(tag, cls, text) {
    var n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text != null) n.textContent = text;
    return n;
  }

  function icon(name, cls) {
    var s = document.createElementNS(SVGNS, 'svg');
    s.setAttribute('viewBox', '0 0 24 24');
    s.setAttribute('aria-hidden', 'true');
    s.setAttribute('class', 'ico' + (cls ? ' ' + cls : ''));
    var u = document.createElementNS(SVGNS, 'use');
    u.setAttribute('href', '#i-' + name);
    s.appendChild(u);
    return s;
  }

  /* write-only-if-changed: keeps the DOM (and its animations) untouched */
  function txt(node, value) {
    var v = value == null ? '' : String(value);
    if (node && node.textContent !== v) node.textContent = v;
  }
  function show(node, on) {
    if (node && node.hidden === !!on) node.hidden = !on;
  }
  function cls(node, name, on) {
    if (node) node.classList.toggle(name, !!on);
  }
  function attr(node, name, value) {
    if (!node) return;
    if (value == null) { if (node.hasAttribute(name)) node.removeAttribute(name); }
    else if (node.getAttribute(name) !== value) node.setAttribute(name, value);
  }

  function nfmt(n) {
    n = Number(n) || 0;
    try { return n.toLocaleString(locale); } catch (e) { return String(n); }
  }
  function plural(n, one, many) { return Number(n) === 1 ? one : many; }

  var UNITS = ['B', 'KB', 'MB', 'GB', 'TB'];
  function fmtBytes(bytes) {
    var b = Number(bytes) || 0, i = 0;
    while (b >= 1024 && i < UNITS.length - 1) { b /= 1024; i += 1; }
    var dec = i === 0 ? 0 : (b < 10 ? 1 : 0);
    var s;
    try { s = b.toLocaleString(locale, { minimumFractionDigits: dec, maximumFractionDigits: dec }); }
    catch (e) { s = b.toFixed(dec); }
    return s + ' ' + UNITS[i];
  }

  function hhmm(iso) {
    if (!iso) return '';
    var d = new Date(iso);
    if (isNaN(d.getTime())) return '';
    try { return d.toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' }); }
    catch (e) { return ''; }
  }

  function join(parts) {
    var out = [];
    for (var i = 0; i < parts.length; i++) {
      var p = parts[i];
      if (p != null && String(p).trim() !== '') out.push(String(p).trim());
    }
    return out.join(' · ');
  }

  /* deterministic avatar hue from the visitor id */
  function hueOf(id) {
    var s = String(id || ''), h = 0;
    for (var i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0;
    return (h % 6) + 1;
  }

  function initialsOf(v) {
    var parts = String(v.name || v.label || '').split(/[^0-9A-Za-zÀ-ÿ]+/).filter(Boolean);
    if (parts.length >= 2) return (parts[0].charAt(0) + parts[1].charAt(0)).toUpperCase();
    if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
    var ip = String(v.ip || '').replace(/[^0-9A-Za-z]/g, '');
    return (ip.slice(0, 2) || '··').toUpperCase();
  }

  /* ------------------------------------------------------------------ *
   *  list diffing — reuse nodes keyed by id
   * ------------------------------------------------------------------ */

  function syncList(host, data, create, update) {
    var map = host.__nodes || (host.__nodes = Object.create(null));
    var keep = Object.create(null);

    for (var i = 0; i < data.length; i++) {
      var d = data[i];
      var id = String(d.id != null ? d.id : i);
      keep[id] = true;
      var node = map[id];
      if (!node) {
        node = create(d);
        node.dataset.id = id;
        map[id] = node;
      }
      update(node, d);
      var at = host.children[i];
      if (at !== node) host.insertBefore(node, at || null);
    }

    for (var key in map) {
      if (!keep[key]) {
        if (map[key].parentNode) map[key].parentNode.removeChild(map[key]);
        delete map[key];
      }
    }
  }

  /* ------------------------------------------------------------------ *
   *  api
   * ------------------------------------------------------------------ */

  function post(path, body) {
    return fetch(path, {
      method: 'POST',
      headers: { 'X-FTE-Token': TOKEN, 'Content-Type': 'application/json' },
      body: JSON.stringify(body || {})
    }).then(function (res) {
      return res.json().catch(function () { return null; }).then(function (data) {
        if (!res.ok) return { ok: false, error: (data && tr(data.error)) || ('HTTP ' + res.status) };
        if (data && data.ok === false) return { ok: false, error: tr(data.error) || tr('La acción no se pudo completar') };
        return { ok: true, data: data };
      });
    }).catch(function (error) {
      return { ok: false, error: tr('No se pudo conectar con la aplicación') + (error && error.message ? ': ' + error.message : '') };
    });
  }

  /* fire an action and surface the failure as a toast */
  function act(path, body, okMessage) {
    return post(path, body).then(function (r) {
      if (!r.ok) toast(r.error, 'error');
      else if (okMessage) toast(okMessage, 'ok');
      return r;
    });
  }

  /* ------------------------------------------------------------------ *
   *  toasts
   * ------------------------------------------------------------------ */

  var toastHost;

  function toast(message, kind) {
    if (!toastHost) toastHost = $('#toasts');
    if (!toastHost || !message) return;

    while (toastHost.children.length >= 4) dismiss(toastHost.firstElementChild, true);

    var t = el('div', 'toast' + (kind ? ' is-' + kind : ''));
    t.appendChild(el('span', 'toast-dot'));
    t.appendChild(el('span', 'toast-msg', message));

    var x = el('button', 'iconbtn');
    x.type = 'button';
    x.setAttribute('aria-label', tr('Cerrar aviso'));
    x.appendChild(icon('x'));
    x.addEventListener('click', function () { dismiss(t); });
    t.appendChild(x);

    toastHost.appendChild(t);
    var timer = setTimeout(function () { dismiss(t); }, 3000);
    t.__timer = timer;
  }

  function dismiss(t, immediate) {
    if (!t || t.__gone) return;
    t.__gone = true;
    clearTimeout(t.__timer);
    if (immediate) { if (t.parentNode) t.parentNode.removeChild(t); return; }
    t.classList.add('is-out');
    setTimeout(function () { if (t.parentNode) t.parentNode.removeChild(t); }, 200);
  }

  /* ------------------------------------------------------------------ *
   *  element cache
   * ------------------------------------------------------------------ */

  var E = {};
  function cache() {
    E.topbar = $('#topbar');
    E.stage = $('#stage');
    E.viewEmpty = $('#view-empty');
    E.viewActive = $('#view-active');
    E.reconnect = $('#reconnect');

    E.linkcard = $('#linkcard');
    E.statusPill = $('#status-pill');
    E.statusText = $('#status-text');
    E.since = $('#share-since');
    E.urlText = $('#url-text');
    E.linkTitle = $('#link-title');
    E.linkDescription = $('#link-description');
    E.btnCopy = $('#btn-copy');
    E.copyLabel = $('#copy-label');
    E.lanLine = $('#lan-line');
    E.linkFoot = $('#link-foot');
    E.lanUrl = $('#lan-url');
    E.btnToggle = $('#btn-share-toggle');
    E.btnOpen = $('#btn-open');
    E.btnPreview = $('#btn-preview');
    E.shareError = $('#share-error');
    E.shareErrorText = $('#share-error-text');
    E.qrWrap = $('#qr-wrap');
    E.qrImg = $('#qr-img');

    E.itemsTotals = $('#items-totals');
    E.itemsList = $('#items-list');
    E.btnClear = $('#btn-clear');

    E.transfersList = $('#transfers-list');
    E.transfersEmpty = $('#transfers-empty');
    E.trCount = $('#tr-count');
    E.visitorsList = $('#visitors-list');
    E.visitorsEmpty = $('#visitors-empty');
    E.viCount = $('#vi-count');

    E.logbox = $('#logbox');
    E.logLines = $('#log-lines');

    E.veil = $('#veil');
    toastHost = $('#toasts');
  }

  /* ------------------------------------------------------------------ *
   *  share / link card
   * ------------------------------------------------------------------ */

  var TONE = {
    idle: 'neutral', stopped: 'neutral',
    preparing: 'warn', installing: 'warn', starting: 'warn', checking: 'warn', stopping: 'warn',
    live: 'ok', error: 'danger'
  };
  var FALLBACK_STATUS = {
    idle: tr('Listo'), preparing: tr('Preparando…'), installing: tr('Preparando la conexión…'),
    starting: tr('Conectando…'), checking: tr('Verificando…'), live: tr('Compartiendo'), stopping: tr('Deteniendo…'),
    stopped: tr('Detenido'), error: tr('Error')
  };
  var BUSY_SHARE = { preparing: 1, installing: 1, starting: 1, checking: 1, live: 1, stopping: 1 };
  var shareActionBusy = false;

  var copyTimer = null, copiedUntil = 0;

  var pendingTimer = null, pendingStart = 0, pendingAttempt = '', selectedLocalQR = '';
  function renderWait() {
    var share = state && state.share;
    if (!share || !pendingStart) return;
    var elapsed = Math.max(0, Math.floor((Date.now() - pendingStart) / 1000));
    txt($('#time-elapsed'), Math.floor(elapsed / 60) + ':' + ('0' + elapsed % 60).slice(-2));
    if (share.status === 'checking') {
      var provider = providerInfo(share.provider);
      attr($('#time-elapsed'), 'title', share.provider === 'cloudflare'
        ? tr('Tiempo transcurrido. La comprobación de Cloudflare dura hasta 15 minutos.') : tr('Tiempo transcurrido'));
      txt(E.linkTitle, provider ? (elapsed < 30 ? tr('Publicando con ') : tr('Esperando a ')) + provider.name : tr('Publicando enlace'));
      if (elapsed < 30) {
        txt(E.linkDescription, tr('El túnel está conectado. Estamos verificando la dirección pública.'));
      } else {
        var checking = share.provider === 'cloudflare' && !share.checkingRoute ? tr('La dirección aún no aparece en el DNS.') : tr('Estamos comprobando el enlace.');
        txt(E.linkDescription, checking + (canSwitch(share) ? tr(' Puedes esperar o cambiar de proveedor.') : ''));
      }
    } else if (elapsed >= 30 && canSwitch(share)) {
      txt(E.linkDescription, tr('La conexión sigue en curso. Puedes esperar o cambiar de proveedor.'));
    }
  }

  function renderShare(share) {
    var status = String(share.status || 'idle');
    var tone = TONE[status] || 'neutral';
    var live = status === 'live' && !!share.url;
    var checking = status === 'checking';
    var preparing = status === 'preparing' || status === 'installing' || status === 'starting' || checking;
    E.btnOpen.disabled = !live;
    E.btnPreview.disabled = !live && !share.lanUrl;
    show(E.btnPreview, !E.btnPreview.disabled && !live && status !== 'stopping');
    var settings = state.settings || {};
    var local = !!settings.localOnly;
    var provider = !local && providerInfo(share.provider);
    var hasItems = state.items && state.items.length;
    var readyMessage = local
      ? tr('Solo en esta red. El enlace usa HTTP sin cifrado.')
      : tr('Mantén la aplicación abierta mientras compartes.');
    if (provider) readyMessage = tr('El tráfico pasa por ') + provider.name + '. ' + tr('Mantén la aplicación abierta mientras compartes.');
    if (!local && !hasItems && settings.uploadsEnabled) readyMessage = tr('Comparte el enlace para recibir archivos') + (provider ? tr(' a través de ') + provider.name : '') + '.';

    if (E.statusPill.className !== 'statuspill is-' + tone) {
      E.statusPill.className = 'statuspill is-' + tone;
    }
    txt(E.statusText, tr(share.statusText) || FALLBACK_STATUS[status] || status);
    show(E.statusPill, live);
    cls(E.linkcard, 'is-live', live);
    cls(E.linkcard, 'is-waiting', preparing);
    show(E.urlText, live);
    var error = status === 'error';
    var stopping = status === 'stopping';
    var errorHint = share.lanUrl ? tr('El enlace local sigue disponible en tu red.') : '';
    if (error && provider && share.lanUrl) {
      errorHint = tr('El enlace local sigue activo. Si reintentas con ') + preferredProvider(settings).name + tr(', se renovarán ambos enlaces.');
    }
    var linkTitle = local ? tr('Enlace local') : tr('Enlace público');
    var displayTitle = tr('Enlace desactivado');
    if (live) displayTitle = linkTitle;
    else if (status === 'installing') displayTitle = provider ? tr('Preparando ') + provider.name : tr('Preparando la conexión');
    else if (status === 'starting') displayTitle = provider ? tr('Conectando con ') + provider.name : tr('Conectando');
    else if (preparing) displayTitle = tr('Preparando enlace');
    else if (error) displayTitle = provider ? tr('Enlace de ') + provider.name + tr(' no disponible') : tr('No se pudo crear el enlace');
    else if (stopping) displayTitle = tr('Cerrando enlace');
    txt(E.linkTitle, displayTitle);
    txt(E.linkDescription, live ? readyMessage : status === 'installing' ? tr('Descargando el componente de conexión.') :
      preparing ? tr('Comprobando la conexión.') : stopping ? tr('Deteniendo las transferencias…') :
      error ? errorHint :
      tr('Pulsa «Compartir» para crear un enlace nuevo.'));
    show(E.linkDescription, !!E.linkDescription.textContent);
    show($('#link-progress'), preparing && !local);
    show($('#time-elapsed'), preparing);
    if (preparing) {
      if (!checking) attr($('#time-elapsed'), 'title', tr('Tiempo transcurrido'));
      if (pendingAttempt !== share.attempt) pendingStart = 0;
      pendingAttempt = share.attempt;
      pendingStart = Date.parse(share.preparingSince) || pendingStart || Date.now();
      if (pendingTimer === null) pendingTimer = setInterval(function () { renderWait(); syncProviderDialog(); }, 1000);
      cls($('#phase-connect'), 'complete', checking);
      attr($('#phase-connect'), 'aria-current', checking ? null : 'step');
      attr($('#phase-publish'), 'aria-current', checking ? 'step' : null);
      renderWait();
    } else if (pendingTimer !== null) {
      clearInterval(pendingTimer);
      pendingTimer = null;
      pendingStart = 0;
    }
    show($('.urlrow'), live);
    show(E.btnCopy, live);
    show(E.btnOpen, live);
    show(E.btnToggle, !error || !!share.lanUrl);
    attr(E.btnOpen, 'title', tr('Abrir ') + linkTitle.toLowerCase());
    txt(E.urlText, live ? share.url : '');
    attr(E.urlText, 'title', live ? share.url : null);

    /* copy button */
    E.btnCopy.disabled = !live;
    paintCopy();

    /* since */
    var sinceText = live && share.since ? tr('desde las ') + hhmm(share.since) : '';
    show(E.since, !!sinceText);
    txt(E.since, sinceText);

    /* lan url */
    var lan = local || stopping ? '' : share.lanUrl || '';
    if (lan !== selectedLocalQR) selectedLocalQR = '';
    cls(E.linkcard, 'has-local-option', !!lan && !live);
    txt($('#lan-label'), !live ? tr('Red local disponible') : tr('Red local'));
    show($('#btn-network-qr'), !!lan && live);
    txt($('#btn-network-qr'), selectedLocalQR ? tr('Ver QR público') : tr('Ver QR local'));
    show(E.lanLine, !!lan);
    show(E.linkFoot, !!lan);
    txt(E.lanUrl, lan);
    attr(E.lanLine, 'title', lan || null);

    /* error */
    var err = status === 'error' ? (tr(share.error) || tr('No se pudo iniciar el túnel')) : '';
    show(E.shareError, !!err);
    txt(E.shareErrorText, err);

    /* toggle */
    var sharing = !!BUSY_SHARE[status] || (error && !!lan);
    txt($('.btn-label', E.btnToggle), preparing ? tr('Cancelar') : sharing ? tr('Dejar de compartir') : tr('Compartir'));
    E.btnToggle.dataset.mode = sharing ? 'stop' : 'start';
    E.btnToggle.disabled = status === 'stopping' || shareActionBusy;
    $('#btn-retry').disabled = shareActionBusy;
    attr($('#btn-retry'), 'title', provider ? tr('Crear un enlace nuevo con ') + preferredProvider(settings).name +
      (lan ? tr(', se renovarán ambos enlaces.') : '.') : null);
    attr(E.btnToggle, 'aria-label', preparing ? tr('Cancelar la preparación del enlace') : sharing ? tr('Dejar de compartir') : tr('Empezar a compartir'));

    if (qrFor !== share.url && copiedUntil) { copiedUntil = 0; paintCopy(); }
    var localQR = local || !!lan && (!live || !!selectedLocalQR);
    var qrURL = localQR && lan ? lan : live ? share.url : '';
    txt($('#qr-caption'), localQR && !local ? tr('QR local') : tr('Ampliar QR'));
    attr(E.qrWrap, 'aria-label', localQR ? tr('Ampliar QR de la red local') : tr('Ampliar QR del enlace público'));
    updateQR(qrURL, localQR);
    syncProviderDialog();
  }

  function paintCopy() {
    var copied = Date.now() < copiedUntil;
    cls(E.btnCopy, 'is-copied', copied);
    txt(E.copyLabel, copied ? tr('Copiado') : tr('Copiar enlace'));
    attr(E.btnCopy, 'aria-label', copied ? tr('Enlace copiado') : tr('Copiar enlace'));
  }

  function flashCopied() {
    copiedUntil = Date.now() + 1600;
    paintCopy();
    clearTimeout(copyTimer);
    copyTimer = setTimeout(function () { copiedUntil = 0; paintCopy(); }, 1650);
  }

  // Keep the UI token out of image URLs and close enlarged codes as soon
  // as the link expires or is replaced.
  var qrFor = null, qrObjectUrl = null;
  function updateQR(url, localQR) {
    if (url === qrFor) return;
    qrFor = url;
    if ($('#qr-dialog').open) dialogClose($('#qr-dialog'));
    show(E.qrWrap, false);
    E.qrImg.removeAttribute('src');
    $('#qr-big').removeAttribute('src');
    if (qrObjectUrl) { URL.revokeObjectURL(qrObjectUrl); qrObjectUrl = null; }
    if (!url) return;
    fetch('/api/qr.png' + (localQR ? '?network=local' : ''), { headers: { 'X-FTE-Token': TOKEN } })
      .then(function (res) { return res.ok ? res.blob() : Promise.reject(res.status); })
      .then(function (blob) {
        if (qrFor !== url) return;
        qrObjectUrl = URL.createObjectURL(blob);
        E.qrImg.src = qrObjectUrl;
        show(E.qrWrap, true);
      })
      .catch(function () {
        if (qrFor === url) qrFor = null;
      });
  }

  /* ------------------------------------------------------------------ *
   *  items
   * ------------------------------------------------------------------ */

  function createItem(d) {
    var li = el('li', 'item');

    var tile = el('span', 'tile');
    if (d.kind === 'folder') {
      tile.classList.add('is-folder');
      tile.appendChild(icon('folder'));
    } else {
      var ext = String(d.ext || '').toUpperCase().slice(0, 4);
      if (ext) {
        tile.classList.add('is-ext');
        if (/^(DOCX?|ODT|RTF|TXT|MD)$/.test(ext)) tile.classList.add('doc');
        if (/^(JPE?G|PNG|HEIC|GIF|SVG|WEBP|MP[34]|MOV|WAV|AVI|MKV)$/.test(ext)) tile.classList.add('media');
        if (/^(XLSX?|CSV|ODS)$/.test(ext)) tile.classList.add('sheet');
        if (/^(ZIP|RAR|7Z|GZ|TAR|XZ|DMG)$/.test(ext)) tile.classList.add('archive');
        if (ext === 'PDF') tile.classList.add('pdf');
        if (ext.length > 3) tile.classList.add('is-long');
        tile.textContent = ext;
      } else {
        tile.appendChild(icon('file'));
      }
    }
    li.appendChild(tile);

    var body = el('div', 'item-body');
    var name = el('div', 'item-name');
    var meta = el('div', 'item-meta');
    var metaText = el('span', 'meta-text');
    var tag = el('span', 'tag', tr('no encontrado'));
    tag.hidden = true;
    meta.appendChild(metaText);
    meta.appendChild(tag);
    body.appendChild(name);
    body.appendChild(meta);
    li.appendChild(body);

    var actions = el('div', 'row-actions');

    var reveal = el('button', 'iconbtn iconbtn-sm');
    reveal.type = 'button';
    reveal.setAttribute('aria-label', /Mac/i.test(navigator.userAgent || '') ? tr('Mostrar en Finder') : tr('Mostrar en el explorador de archivos'));
    reveal.title = tr('Mostrar en el explorador de archivos');
    reveal.appendChild(icon('reveal'));
    reveal.addEventListener('click', function () {
      act('/api/items/reveal', { id: li.dataset.id });
    });

    var remove = el('button', 'iconbtn iconbtn-sm is-danger');
    remove.type = 'button';
    remove.setAttribute('aria-label', tr('Quitar de la lista'));
    remove.title = tr('Quitar de la lista');
    remove.appendChild(icon('x'));
    remove.addEventListener('click', function () {
      act('/api/items/remove', { ids: [li.dataset.id] });
    });

    var more = el('button', 'iconbtn iconbtn-sm');
    more.type = 'button'; more.appendChild(icon('more')); more.title = tr('Más opciones');
    more.setAttribute('aria-label', tr('Más opciones del archivo')); more.setAttribute('aria-haspopup', 'menu');
    more.addEventListener('click', function () { openItemMenu(li.__item, more); });
    li.tabIndex = 0;
    li.addEventListener('contextmenu', function (event) { event.preventDefault(); openItemMenu(li.__item, li, event.clientX, event.clientY); });
    li.addEventListener('keydown', function (event) { if (event.key === 'ContextMenu' || (event.shiftKey && event.key === 'F10')) { event.preventDefault(); openItemMenu(li.__item, li); } });
    var protection = el('span', 'item-protection', tr('Protegido')); protection.hidden = true;
    protection.insertBefore(icon('lock'), protection.firstChild);
    meta.appendChild(protection);
    li.__protection = protection;
    actions.appendChild(reveal);
    actions.appendChild(more);
    actions.appendChild(remove);
    li.appendChild(actions);

    li.__refs = { name: name, metaText: metaText, tag: tag, tile: tile };
    return li;
  }

  function updateItem(li, d) {
    var r = li.__refs;
    li.__item = d;
    show(li.__protection, !!d.protected);
    txt(r.name, d.name || '');
    attr(li, 'title', d.path || d.name || null);

    var bits = [d.sizeText || fmtBytes(d.size)];
    if (d.kind === 'folder') {
      bits.push(nfmt(d.fileCount) + ' ' + plural(d.fileCount, tr('archivo'), tr('archivos')));
    }
    txt(r.metaText, join(bits));

    cls(li, 'is-missing', !!d.missing);
    show(r.tag, !!d.missing);
  }

  function renderItems(items, totals) {
    syncList(E.itemsList, items, createItem, updateItem);
    show($('#drop-more'), items.length === 1);
    txt(E.itemsTotals, join([
      nfmt(totals.files) + ' ' + plural(totals.files, tr('archivo'), tr('archivos')),
      totals.bytesText || fmtBytes(totals.bytes)
    ]));
  }

  /* ------------------------------------------------------------------ *
   *  transfers
   * ------------------------------------------------------------------ */

  var TR_STATE = { done: tr('Completada'), cancelled: tr('Cancelada'), error: tr('Error') };

  function createTransfer(d) {
    var li = el('li', 'tr');

    var top = el('div', 'tr-top');
    var kind = el('span', 'tr-kind');
    kind.appendChild(icon(d.kind === 'zip' ? 'archive' : d.kind === 'upload' ? 'tray' : 'download'));
    kind.title = d.kind === 'upload' ? tr('Recepción') : tr('Descarga');
    var name = el('span', 'tr-name');
    var ip = el('span', 'tr-ip mono');
    var pct = el('span', 'tr-pct');

    var cancel = el('button', 'iconbtn iconbtn-sm is-danger tr-cancel');
    cancel.type = 'button';
    cancel.setAttribute('aria-label', tr('Cancelar esta transferencia'));
    cancel.title = tr('Cancelar');
    cancel.appendChild(icon('x'));
    cancel.addEventListener('click', function () {
      act('/api/transfers/cancel', { id: li.dataset.id });
    });

    top.appendChild(kind);
    top.appendChild(name);
    top.appendChild(ip);
    top.appendChild(pct);
    top.appendChild(cancel);

    var bar = el('div', 'bar');
    bar.setAttribute('role', 'progressbar');
    bar.setAttribute('aria-valuemin', '0');
    bar.setAttribute('aria-valuemax', '100');
    var fill = el('div', 'bar-fill');
    bar.appendChild(fill);

    var meta = el('div', 'tr-meta');
    var state = el('span', 'tr-state');
    var rest = el('span', 'tr-rest');
    meta.appendChild(state);
    meta.appendChild(rest);

    li.appendChild(top);
    li.appendChild(bar);
    li.appendChild(meta);

    li.__refs = { name: name, ip: ip, pct: pct, bar: bar, fill: fill, state: state, rest: rest, cancel: cancel };
    return li;
  }

  function updateTransfer(li, d) {
    var r = li.__refs;
    var status = String(d.status || 'active');
    var active = status === 'active';

    txt(r.name, d.name || '');
    attr(li, 'title', join([d.name, d.ip]));
    txt(r.ip, d.ip || '');

    var p = Math.max(0, Math.min(100, Number(d.percent) || 0));
    txt(r.pct, active && !d.total ? (d.kind === 'zip' ? 'ZIP' : '') : Math.round(p) + '%');
    attr(r.bar, 'aria-label', tr('Transferencia de ') + (d.name || tr('archivo')));
    attr(r.bar, 'aria-valuenow', active && !d.total ? null : String(Math.round(status === 'done' ? 100 : p)));
    cls(r.bar, 'is-indeterminate', active && !d.total);

    var w = (status === 'done' ? 100 : p).toFixed(1) + '%';
    if (r.fill.style.width !== w) r.fill.style.width = w;

    cls(li, 'is-active', active);
    cls(li, 'is-done', status === 'done');
    cls(li, 'is-cancelled', status === 'cancelled');
    cls(li, 'is-error', status === 'error');

    show(r.cancel, active);

    if (active) {
      txt(r.state, '');
      txt(r.rest, join([
        d.total ? fmtBytes(d.bytes) + ' de ' + fmtBytes(d.total) : fmtBytes(d.bytes),
        d.speedText,
        d.etaText
      ]));
    } else {
      txt(r.state, d.kind === 'upload' && status === 'done' ? tr('Recibido') : TR_STATE[status] || status);
      txt(r.rest, ' · ' + fmtBytes(d.bytes));
    }
    attr(r.state, 'hidden', active ? '' : null);
  }

  function renderTransfers(transfers) {
    syncList(E.transfersList, transfers, createTransfer, updateTransfer);
    show(E.transfersEmpty, transfers.length === 0);
    var activeCount = 0;
    for (var i = 0; i < transfers.length; i++) if (transfers[i].status === 'active') activeCount++;
    txt(E.trCount, activeCount ? activeCount + tr(' en curso') : String(transfers.length));
    return activeCount;
  }

  /* ------------------------------------------------------------------ *
   *  visitors
   * ------------------------------------------------------------------ */

  function createVisitor(d) {
    var li = el('li', 'vis');

    var avatar = el('span', 'avatar av-' + hueOf(d.id));

    var body = el('div', 'vis-body');
    var top = el('div', 'vis-top');
    var ip = el('button', 'vis-ip visitor-name-button');
    ip.type = 'button'; ip.title = tr('Cambiar nombre');
    ip.addEventListener('click', function () { renameVisitor(li.__visitor); });
    var dot = el('span', 'onlinedot');
    top.appendChild(ip);
    top.appendChild(dot);
    var label = el('div', 'vis-label');
    body.appendChild(top);
    body.appendChild(label);

    var stats = el('span', 'vis-stats');

    var actions = el('div', 'row-actions');
    var forget = el('button', 'iconbtn iconbtn-sm is-danger');
    forget.type = 'button';
    forget.setAttribute('aria-label', tr('Olvidar este visitante'));
    forget.title = tr('Olvidar visitante');
    forget.appendChild(icon('user-minus'));
    forget.addEventListener('click', function () {
      act('/api/visitors/forget', { id: li.dataset.id });
    });
    var block = el('button', 'iconbtn iconbtn-sm'); block.type = 'button'; block.appendChild(icon('block'));
    block.addEventListener('click', function () { blockVisitor(li.__visitor); });
    li.__block = block;
    actions.appendChild(block);
    actions.appendChild(forget);

    li.appendChild(avatar);
    li.appendChild(body);
    li.appendChild(stats);
    li.appendChild(actions);

    li.__refs = { avatar: avatar, ip: ip, dot: dot, label: label, stats: stats };
    return li;
  }

  function updateVisitor(li, d) {
    var r = li.__refs;
    txt(r.avatar, initialsOf(d));
    li.__visitor = d;
    txt(r.ip, d.name || d.ip || '—');
    txt(r.label, join([d.name ? d.ip : '', d.label || tr('Visitante')]));
    attr(li.__block, 'aria-label', d.blocked ? tr('Desbloquear visitante') : tr('Bloquear visitante'));
    attr(li.__block, 'title', d.blocked ? tr('Desbloquear') : tr('Bloquear'));
    cls(li, 'is-blocked', !!d.blocked);
    attr(li, 'title', join([d.label, d.ip, d.lastSeen ? tr('visto a las ') + hhmm(d.lastSeen) : '']) || null);
    cls(r.dot, 'is-online', !!d.online);
    attr(r.dot, 'title', d.online ? tr('En línea') : tr('Desconectado'));
    txt(r.stats, nfmt(d.downloads) + ' ' + plural(d.downloads, tr('descarga'), tr('descargas')) + '\n' + (d.bytesText || fmtBytes(d.bytes)));
  }

  function renderVisitors(visitors) {
    syncList(E.visitorsList, visitors, createVisitor, updateVisitor);
    show(E.visitorsEmpty, visitors.length === 0);
    var online = 0;
    for (var i = 0; i < visitors.length; i++) if (visitors[i].online) online++;
    txt(E.viCount, online ? online + tr(' en línea') : String(visitors.length));
    return online;
  }

  /* ------------------------------------------------------------------ *
   *  log
   * ------------------------------------------------------------------ */

  var logSig = null;

  function renderLog(log) {
    var last = log[log.length - 1];
    var sig = log.length + '|' + (last ? last.time + '|' + last.text : '');
    if (sig === logSig) return;
    logSig = sig;

    var box = E.logLines;
    var stuck = !E.logbox.open ||
      (box.scrollHeight - box.scrollTop - box.clientHeight) < 28;

    var frag = document.createDocumentFragment();
    for (var i = 0; i < log.length; i++) {
      var entry = log[i] || {};
      var line = el('div', 'logline lv-' + (entry.level || 'info'));
      line.appendChild(el('span', 'logline-time', entry.time || ''));
      line.appendChild(el('span', 'logline-text', tr(entry.text) || ''));
      frag.appendChild(line);
    }
    box.replaceChildren(frag);
    if (stuck) box.scrollTop = box.scrollHeight;
  }

  /* ------------------------------------------------------------------ *
   *  master render
   * ------------------------------------------------------------------ */

  var state = null, gotState = false;

  function apply(next) {
    if (!next || typeof next !== 'object') return;
    gotState = true;
    state = next;
    render();
  }

  function render() {
    var s = state || {};
    var items = Array.isArray(s.items) ? s.items : [];
    var totals = s.totals || { items: items.length, files: 0, bytes: 0, bytesText: '' };
    var share = s.share || {};
    var visitors = Array.isArray(s.visitors) ? s.visitors : [];
    var transfers = Array.isArray(s.transfers) ? s.transfers : [];
    var stats = s.stats || {};
    var log = Array.isArray(s.log) ? s.log : [];

    var empty = items.length === 0 && !BUSY_SHARE[share.status] && share.status !== 'error';
    renderExtended(s);
    renderShare(share);
    show(E.viewEmpty, empty);
    show(E.viewActive, !empty);
    if (empty) {
      // Remove old paths and visitor names from the hidden workspace.
      if (E.itemsList.children.length) syncList(E.itemsList, []);
      if (E.visitorsList.children.length) syncList(E.visitorsList, []);
      if (E.transfersList.children.length) syncList(E.transfersList, []);
      if (!$('#item-menu').hidden) closeItemMenu(false);
      updateQR('');
      return;
    }

    renderItems(items, totals);
    var activeCount = renderTransfers(transfers);
    renderVisitors(visitors);
    renderLog(log);

    var downloads = stats.downloads || 0;
    var uploads = stats.uploads || 0;
    txt($('#session-bytes'), join([
      downloads ? '↑ ' + fmtBytes(stats.bytes) : '',
      uploads ? '↓ ' + fmtBytes(stats.receivedBytes) : ''
    ]));
    txt($('#session-stats'), join([
      nfmt(downloads) + ' ' + plural(downloads, tr('descarga'), tr('descargas')),
      uploads ? nfmt(uploads) + ' ' + plural(uploads, tr('subida'), tr('subidas')) : '',
      nfmt(visitors.length) + ' ' + plural(visitors.length, tr('visitante'), tr('visitantes')),
      activeCount ? activeCount + tr(' en curso') : ''
    ]));
  }

  /* ------------------------------------------------------------------ *
   *  actions wiring
   * ------------------------------------------------------------------ */

  var addBusy = null;   /* "add-files" | "add-folder" | null — native dialogs are modal */

  function paintAddButtons() {
    var btns = document.querySelectorAll('[data-act]');
    for (var i = 0; i < btns.length; i++) {
      var b = btns[i];
      b.classList.toggle('is-busy', addBusy === b.dataset.act);
      b.disabled = !!addBusy && addBusy !== b.dataset.act;
    }
  }

  function runAdd(action) {
    if (addBusy) return;
    addBusy = action;
    paintAddButtons();
    post('/api/items/' + action).then(function (r) {
      addBusy = null;
      paintAddButtons();
      syncProviderDialog();
      if (!r.ok) toast(r.error, 'error');
    });
  }

  var clearArmed = false, clearTimer = null;

  function paintClear() {
    cls(E.btnClear, 'btn-danger', clearArmed);
    txt($('.btn-label', E.btnClear), clearArmed ? tr('¿Vaciar todo?') : tr('Vaciar'));
    attr(E.btnClear, 'aria-label', clearArmed
      ? tr('Confirmar: quitar todos los elementos')
      : tr('Quitar todos los elementos'));
  }

  function disarmClear() {
    clearArmed = false;
    clearTimeout(clearTimer);
    paintClear();
  }

  function bind() {
    document.addEventListener('click', function (ev) {
      var b = ev.target.closest ? ev.target.closest('[data-act]') : null;
      if (b && b.dataset.act) runAdd(b.dataset.act);
    });

    $('#btn-copy-local').addEventListener('click', function () {
      act('/api/share/copy-local', null, tr('Enlace local copiado'));
    });
    $('#btn-network-qr').addEventListener('click', function () {
      selectedLocalQR = selectedLocalQR ? '' : state.share.lanUrl;
      renderShare(state.share);
    });
    E.qrWrap.addEventListener('click', function () {
      if (!qrObjectUrl) return;
      $('#qr-big').src = qrObjectUrl;
      var isLocal = qrFor === state.share.lanUrl;
      if (isLocal && !(state.settings && state.settings.localOnly)) selectedLocalQR = qrFor;
      txt($('#qr-title'), isLocal ? tr('Compartir en la red local') : tr('Abrir en otro dispositivo'));
      txt($('#qr-hint'), isLocal
        ? tr('Escanea el código desde la misma red de confianza. El enlace usa HTTP sin cifrado.')
        : tr('Escanea el código con la cámara para abrir el enlace.'));
      dialogOpen($('#qr-dialog'));
    });
    $('#qr-close').addEventListener('click', function () { dialogClose($('#qr-dialog')); });

    E.btnCopy.addEventListener('click', function () {
      post('/api/share/copy').then(function (r) {
        if (r.ok) flashCopied();
        else toast(r.error, 'error');
      });
    });

    E.btnToggle.addEventListener('click', function () {
      if (shareActionBusy) return;
      var stop = E.btnToggle.dataset.mode === 'stop';
      // The server acknowledges startup immediately. Progress comes over SSE.
      shareActionBusy = true;
      E.btnToggle.disabled = true;
      act(stop ? '/api/share/stop' : '/api/share/start').then(function () {
        shareActionBusy = false;
        render();
      });
    });

    $('#btn-retry').addEventListener('click', function () {
      if (shareActionBusy) return;
      shareActionBusy = true;
      $('#btn-retry').disabled = true;
      act('/api/share/start').then(function () { shareActionBusy = false; render(); });
    });

    E.btnOpen.addEventListener('click', function () { act('/api/share/open'); });
    E.btnPreview.addEventListener('click', function () { act('/api/share/open'); });

    E.btnClear.addEventListener('click', function () {
      if (clearArmed) {
        disarmClear();
        act('/api/items/clear');
        return;
      }
      clearArmed = true;
      paintClear();
      clearTimeout(clearTimer);
      clearTimer = setTimeout(disarmClear, 3000);
    });
    E.btnClear.addEventListener('blur', function () {
      if (clearArmed) setTimeout(disarmClear, 120);
    });

    $('#btn-hide').addEventListener('click', function () { post('/api/window/hide'); });

    E.logbox.addEventListener('toggle', function () {
      if (E.logbox.open) E.logLines.scrollTop = E.logLines.scrollHeight;
    });

    E.stage.addEventListener('scroll', function () {
      cls(E.topbar, 'is-scrolled', E.stage.scrollTop > 2);
    }, { passive: true });

    document.addEventListener('keydown', function (ev) {
      if (ev.key === 'Escape' && clearArmed) disarmClear();
      if (modalOpen()) return;
      if ((ev.metaKey || ev.ctrlKey) && ev.key === ',') {
        ev.preventDefault(); openSettings('general'); return;
      }
      var target = ev.target;
      if (target && (target.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(target.tagName))) return;
      if ((ev.metaKey || ev.ctrlKey) && !ev.altKey && String(ev.key).toLowerCase() === 'o') {
        ev.preventDefault();
        runAdd(ev.shiftKey ? 'add-folder' : 'add-files');
      }
    });
  }

  /* ------------------------------------------------------------------ *
   *  drag & drop affordance
   *  The desktop loads from loopback instead of wails://. Use the injected
   *  native bridge, keeping paths out of HTTP and the public frontend.
   * ------------------------------------------------------------------ */

  var dragDepth = 0, dragTimer = null;

  function veilOn() {
    cls(E.veil, 'is-on', true);
    clearTimeout(dragTimer);
    dragTimer = setTimeout(veilOff, 1200);  /* safety: the native drop can swallow `drop` */
  }
  function veilOff() {
    dragDepth = 0;
    clearTimeout(dragTimer);
    cls(E.veil, 'is-on', false);
  }

  function modalOpen() {
    return $('#settings-dialog').open || $('#qr-dialog').open || $('#edit-dialog').open || $('#provider-dialog').open;
  }

  function bindDnd() {
    var webview = window.chrome && window.chrome.webview;
    function connectNative() {
      var bridge = window._wails;
      if (!bridge || !bridge.invoke || !bridge.flags || !bridge.flags.enableFileDrop) return;
      var send = webview ? webview.postMessage.bind(webview) : bridge.invoke;
      bridge.handleDragEnter = bridge.handleDragOver = function () {
        if (!modalOpen()) veilOn();
      };
      bridge.handleDragLeave = veilOff;
      bridge.handlePlatformFileDrop = function (paths) {
        veilOff();
        if (modalOpen() || !Array.isArray(paths) || !paths.length) return;
        send('fte:drop:' + TOKEN + ':' + JSON.stringify(paths));
      };
      // Without the bundled Wails page runtime, pending drops would stay
      // queued forever. Only signal readiness after installing the callbacks.
      send('wails:runtime:ready');
    }
    window.addEventListener('wails:runtime-config-ready', connectNative);
    connectNative();

    E.topbar.addEventListener('mousedown', function (event) {
      if (event.button !== 0 || event.target.closest('button') || modalOpen()) return;
      var bridge = window._wails;
      if (bridge && bridge.invoke && /Mac/i.test(navigator.userAgent)) {
        bridge.invoke(event.detail === 2 ? 'wails:drag:doubleclick' : 'wails:drag');
      }
    });
    function filesOnly(ev) {
      return ev.dataTransfer && Array.prototype.indexOf.call(ev.dataTransfer.types, 'Files') !== -1;
    }
    window.addEventListener('dragenter', function (ev) {
      ev.preventDefault();
      if (!filesOnly(ev) || modalOpen()) return;
      dragDepth++;
      veilOn();
    });
    window.addEventListener('dragover', function (ev) {
      ev.preventDefault();
      if (!filesOnly(ev) || modalOpen()) return;
      ev.dataTransfer.dropEffect = 'copy';
      if (dragDepth < 1) dragDepth = 1;
      veilOn();
    });
    window.addEventListener('dragleave', function (ev) {
      ev.preventDefault();
      dragDepth = Math.max(0, dragDepth - 1);
      if (dragDepth === 0) veilOff();
    });
    window.addEventListener('drop', function (ev) {
      ev.preventDefault();
      veilOff();
      // macOS and GTK intercept drops themselves. WebView2 requires the
      // original File objects so the host can resolve their filesystem paths.
      if (!webview || !filesOnly(ev) || modalOpen() || !ev.isTrusted) return;
      var files = Array.from(ev.dataTransfer.files);
      if (!files.length) return;
      if (!webview.postMessageWithAdditionalObjects) {
        toast(tr('Usa los botones para añadir archivos o actualiza WebView2.'), 'error');
        return;
      }
      var position = Math.round(ev.clientX) + ':' + Math.round(ev.clientY);
      webview.postMessageWithAdditionalObjects('file:drop:' + position, files);
    });
    window.addEventListener('dragend', veilOff);
    window.addEventListener('blur', veilOff);
  }

  /* ------------------------------------------------------------------ *
   *  transport
   * ------------------------------------------------------------------ */

  var es = null, everOpen = false;

  function setReconnecting(on) {
    show(E.reconnect, on);
  }

  function connect() {
    if (es) { try { es.close(); } catch (e) {} }
    var url = '/api/events' + (TOKEN ? '?t=' + encodeURIComponent(TOKEN) : '');
    es = new EventSource(url);

    es.addEventListener('open', function () {
      everOpen = true;
      setReconnecting(false);
    });

    es.addEventListener('state', function (ev) {
      setReconnecting(false);
      try { apply(JSON.parse(ev.data)); } catch (e) {}
    });

    es.addEventListener('error', function () {
      /* EventSource reconnects on its own; just hint at it */
      setReconnecting(true);
      if (!everOpen) setTimeout(function () { if (es && es.readyState === 2) connect(); }, 2000);
    });
  }

  function loadState() {
    return fetch('/api/state', { headers: { 'X-FTE-Token': TOKEN } })
      .then(function (res) {
        if (!res.ok) throw new Error('HTTP ' + res.status);
        return res.json();
      })
      .then(apply)
      .catch(function (error) {
        toast(tr('No se pudo cargar el estado de la aplicación') + (error && error.message ? ': ' + error.message : ''), 'error');
        if (!state || !state.settings) apply({ items: [] });
      });
  }

  /* ------------------------------------------------------------------ *
   *  boot
   * ------------------------------------------------------------------ */

  /* Settings, access decisions and file actions stay on the guarded UI API. */
  var settingsTab = 'general', passwordChanged = false, passwordCleared = false, settingsOpening = false;
  var menuReturnFocus = null, editAction = null, editReturnFocus = null, editVersion = 0;
  var seenRequests = Object.create(null), didSeeRequests = false;

  function applyTheme(theme) {
    theme = theme === 'dark' ? 'dark' : 'light';
    document.documentElement.setAttribute('data-theme', theme);
    try { localStorage.setItem('fte-theme', theme); } catch (e) {}
    var label = theme === 'dark' ? tr('Cambiar a tema claro') : tr('Cambiar a tema oscuro');
    attr($('#btn-theme'), 'aria-label', label);
    attr($('#btn-theme'), 'title', label);
  }

  function dialogOpen(dialog) {
    if (dialog.open) return;
    if (typeof dialog.showModal === 'function') dialog.showModal();
    else dialog.setAttribute('open', '');
  }
  function dialogClose(dialog) {
    if (typeof dialog.close === 'function') dialog.close();
    else dialog.removeAttribute('open');
  }
  function inlineError(node, message) { txt(node, message || ''); show(node, !!message); }
  function refreshAction(path, body, message) {
    return act(path, body, message).then(function (result) {
      if (result.ok) return loadState().then(function () { return result; });
      return result;
    });
  }

  /* The preference applies to future links. A switch only applies to the
     attempt the user saw, even if a tunnel becomes ready during the dialog. */
  var providers = [
    { id: 'cloudflare', name: 'Cloudflare', detail: tr('La publicación del enlace puede tardar varios minutos.') },
    { id: 'pinggy', name: 'Pinggy', detail: tr('Hasta 60 min. El aviso inicial puede mostrar tu IP pública.') },
    { id: 'localhost.run', name: 'localhost.run', detail: tr('Dirección temporal y ancho de banda compartido.') }
  ];
  var promptAttempt = '', seenAttempt = '', savingPrompt = null;

  function providerInfo(id) {
    return providers.find(function (option) { return option.id === id; });
  }
  function preferredProvider(settings) {
    return providerInfo(settings.provider) || providers[0];
  }
  function hidePrompt(settings) {
    return savingPrompt === null ? !!settings.hideProviderPrompt : savingPrompt;
  }
  function providerOptions(id, preferred, exclude) {
    var container = $('#' + id);
    container.textContent = '';
    var choices = providers.filter(function (option) { return option.id !== exclude; });
    if (preferred === exclude) preferred = choices[0].id;
    choices.forEach(function (option) {
      var label = el('label', 'provider-option');
      var radio = el('input');
      radio.type = 'radio';
      radio.name = id;
      radio.value = option.id;
      radio.checked = option.id === preferred;
      label.appendChild(radio);
      var text = el('span', '', option.name);
      text.appendChild(el('span', 'field-hint', option.detail));
      label.appendChild(text);
      container.appendChild(label);
    });
  }
  function selectedProvider(id) {
    var inputs = $('#' + id).querySelectorAll('input');
    for (var i = 0; i < inputs.length; i++) {
      if (inputs[i].checked) return providerInfo(inputs[i].value);
    }
  }
  function canSwitch(share) {
    return !!(share && share.attempt && providerInfo(share.provider) && state.settings && !state.settings.localOnly &&
      ['installing', 'starting', 'checking', 'error'].indexOf(share.status) >= 0);
  }
  function updateProviderText(share) {
    var current = providerInfo(share.provider);
    var next = selectedProvider('provider-options');
    var failed = share.status === 'error';
    var reason = tr('Seguimos conectando con ') + current.name + '.';
    if (failed) reason = tr('El enlace de ') + current.name + tr(' no está disponible.');
    else if (share.status === 'checking') {
      reason = share.provider === 'cloudflare' && !share.checkingRoute ? tr('Cloudflare aún no ha publicado la dirección en el DNS.')
        : tr('Estamos comprobando el enlace de ') + current.name + '.';
    }
    txt($('#provider-reason'), reason + tr(' El cambio solo afectará a esta sesión.'));
    txt($('#provider-impact'), tr('El tráfico pasará por ') + next.name + '.' +
      (share.lanUrl ? tr(' Se conservará el enlace local.') : ''));
    txt($('#provider-confirm-label'), shareActionBusy ? tr('Cambiando…') : tr('Probar ') + next.name);
    txt($('#provider-cancel'), failed || shareActionBusy ? tr('Cerrar') : tr('Seguir esperando'));
  }
  function closeProviderDialog() {
    if (!promptAttempt) return;
    promptAttempt = '';
    dialogClose($('#provider-dialog'));
    var hide = $('#provider-hide').checked;
    if (hide === hidePrompt(state.settings || {})) return;
    savingPrompt = hide;
    act('/api/settings', { hideProviderPrompt: hide }).then(function (result) {
      if (result.ok && state.settings) state.settings.hideProviderPrompt = hide;
      savingPrompt = null;
    });
  }
  function syncProviderDialog(manual) {
    var share = state && state.share;
    var eligible = canSwitch(share);
    show($('#btn-provider'), eligible);
    $('#btn-provider').disabled = shareActionBusy;
    if (promptAttempt) {
      if (eligible && share.attempt === promptAttempt) {
        updateProviderText(share);
        return;
      }
      closeProviderDialog();
    }
    if (!eligible || shareActionBusy || modalOpen() || settingsOpening || addBusy) return;
    if (manual !== true) {
      if (hidePrompt(state.settings) || share.attempt === seenAttempt || document.visibilityState === 'hidden') return;
      if (share.status !== 'error' && (!pendingStart || Date.now() - pendingStart < 30000)) return;
      if (!$('#item-menu').hidden || dragDepth > 0) return;
    }
    seenAttempt = promptAttempt = share.attempt;
    providerOptions('provider-options', preferredProvider(state.settings).id, share.provider);
    $('#provider-hide').checked = hidePrompt(state.settings);
    inlineError($('#provider-error'), '');
    updateProviderText(share);
    dialogOpen($('#provider-dialog'));
  }
  function bindProviderDialog() {
    $('#btn-provider').addEventListener('click', function () { syncProviderDialog(true); });
    $('#provider-options').addEventListener('change', function () { updateProviderText(state.share); });
    $('#provider-close').addEventListener('click', closeProviderDialog);
    $('#provider-cancel').addEventListener('click', closeProviderDialog);
    $('#provider-dialog').addEventListener('cancel', function (event) {
      event.preventDefault();
      closeProviderDialog();
    });
    $('#provider-confirm').addEventListener('click', function () {
      var next = selectedProvider('provider-options');
      var attempt = promptAttempt;
      var share = state.share;
      if (shareActionBusy || !canSwitch(share) || share.attempt !== attempt || !next || next.id === share.provider) return;
      var button = this;
      shareActionBusy = button.disabled = true;
      var choices = $('#provider-options').querySelectorAll('input');
      for (var i = 0; i < choices.length; i++) choices[i].disabled = true;
      cls(button, 'is-busy', true);
      updateProviderText(share);
      inlineError($('#provider-error'), '');
      post('/api/share/switch', { provider: next.id, attempt: attempt }).then(function (result) {
        shareActionBusy = button.disabled = false;
        for (var i = 0; i < choices.length; i++) choices[i].disabled = false;
        cls(button, 'is-busy', false);
        if (result.ok) {
          if (promptAttempt === attempt) closeProviderDialog();
          if (state.share && state.share.attempt === attempt) loadState();
        } else if (promptAttempt === attempt) {
          inlineError($('#provider-error'), result.error);
        } else {
          toast(result.error, 'error');
        }
        render();
      });
    });
    // Let a user finish a settings edit or a QR scan before suggesting a switch.
    ['settings-dialog', 'edit-dialog', 'qr-dialog'].forEach(function (id) {
      $('#' + id).addEventListener('close', syncProviderDialog);
    });
    document.addEventListener('visibilitychange', syncProviderDialog);
  }

  function openEdit(options) {
    editAction = options.submit; editVersion++;
    $('#edit-submit').disabled = false;
    editReturnFocus = document.activeElement;
    txt($('#edit-title'), options.title);
    txt($('#edit-description'), options.description || '');
    show($('#edit-description'), !!options.description);
    txt($('#edit-label'), options.label || '');
    show($('#edit-field'), options.input !== false);
    var input = $('#edit-input');
    input.type = options.type || 'text';
    input.value = options.value || '';
    input.maxLength = options.maxLength || 256;
    input.required = !!options.required;
    input.autocomplete = options.type === 'password' ? 'new-password' : 'off';
    txt($('#edit-submit'), options.confirm || tr('Guardar'));
    cls($('#edit-submit'), 'btn-danger', !!options.destructive);
    inlineError($('#edit-error'), '');
    dialogOpen($('#edit-dialog'));
    setTimeout(function () { (options.input === false ? $('#edit-submit') : input).focus(); }, 0);
  }

  function editItemPassword(item, remove) {
    openEdit({
      title: remove ? tr('Quitar contraseña') : item.protected ? tr('Cambiar contraseña') : tr('Proteger con contraseña'),
      description: remove ? tr('Se podrá descargar «') + item.name + tr('» sin esta contraseña.') : item.name + (item.kind === 'folder' ? tr(' · La contraseña se aplica a los archivos de la carpeta.') : ''),
      label: tr('Nueva contraseña'), type: 'password', input: !remove, required: !remove,
      confirm: remove ? tr('Quitar contraseña') : tr('Guardar contraseña'),
      submit: function (value) { return post('/api/items/password', { id: item.id, password: remove ? '' : value }); }
    });
  }

  function closeItemMenu(restore) {
    show($('#item-menu'), false);
    if (restore && menuReturnFocus && typeof menuReturnFocus.focus === 'function') menuReturnFocus.focus();
  }
  function openItemMenu(item, anchor, x, y) {
    var menu = $('#item-menu');
    menu.replaceChildren();
    menuReturnFocus = anchor;
    function option(label, action, danger) {
      var button = el('button', danger ? 'is-danger' : '', label);
      button.type = 'button'; button.setAttribute('role', 'menuitem');
      button.addEventListener('click', function () { closeItemMenu(true); action(); });
      menu.appendChild(button);
    }
    option(tr('Mostrar en el explorador'), function () { refreshAction('/api/items/reveal', { id: item.id }); });
    option(item.protected ? tr('Cambiar contraseña…') : tr('Proteger con contraseña…'), function () { editItemPassword(item, false); });
    if (item.protected) option(tr('Quitar contraseña…'), function () { editItemPassword(item, true); });
    menu.appendChild(el('hr'));
    option(tr('Quitar de la lista'), function () { refreshAction('/api/items/remove', { ids: [item.id] }); }, true);
    show(menu, true);
    var rect = anchor.getBoundingClientRect();
    menu.style.left = Math.max(8, Math.min(x == null ? rect.right - 230 : x, window.innerWidth - menu.offsetWidth - 8)) + 'px';
    menu.style.top = Math.max(8, Math.min(y == null ? rect.bottom + 3 : y, window.innerHeight - menu.offsetHeight - 8)) + 'px';
    menu.querySelector('button').focus();
  }

  function renameVisitor(visitor) {
    openEdit({ title: tr('Nombre del visitante'), description: visitor.ip, label: tr('Nombre'),
      value: visitor.name || '', maxLength: 80,
      submit: function (name) { return post('/api/visitors/name', { ip: visitor.ip, name: name.trim() }); }
    });
  }
  function blockVisitor(visitor) {
    return refreshAction('/api/visitors/block', { ip: visitor.ip, blocked: !visitor.blocked }, visitor.blocked ? tr('Visitante desbloqueado') : tr('Visitante bloqueado'));
  }
  function deleteHistory(visitor) {
    openEdit({ title: tr('Borrar del historial'), description: tr('Se borrará el registro de ') + (visitor.name || visitor.ip) + '.', input: false,
      confirm: tr('Borrar historial'), destructive: true,
      submit: function () { return post('/api/history/delete', { ip: visitor.ip }); }
    });
  }

  function showSettingsTab(name, focus) {
    settingsTab = name;
    $('.settings-content').scrollTop = 0;
    if (name === 'history') renderHistory();
    var tabs = document.querySelectorAll('[data-settings-tab]');
    for (var i = 0; i < tabs.length; i++) {
      var selected = tabs[i].dataset.settingsTab === name;
      tabs[i].setAttribute('aria-selected', String(selected));
      tabs[i].tabIndex = selected ? 0 : -1;
      show($('#settings-' + tabs[i].dataset.settingsTab), selected);
      if (selected && focus) tabs[i].focus();
    }
  }
  function openSettings(tab) {
    settingsTab = tab || 'general';
    if (state && state.settings) { showSettings(state.settings); return; }
    if (settingsOpening) return;
    settingsOpening = true;
    var button = $('#btn-settings');
    button.disabled = true; attr(button, 'aria-busy', 'true');
    var controller = typeof AbortController === 'function' ? new AbortController() : null;
    var timer = controller ? setTimeout(function () { controller.abort(); }, 10000) : null;
    fetch('/api/state', { headers: { 'X-FTE-Token': TOKEN }, signal: controller ? controller.signal : undefined })
      .then(function (response) {
        return response.json().catch(function () {
          throw new Error(response.ok ? tr('La aplicación devolvió una respuesta no válida') : 'HTTP ' + response.status);
        }).then(function (snapshot) {
          if (!response.ok) throw new Error(snapshot.error || 'HTTP ' + response.status);
          if (!snapshot.settings || typeof snapshot.settings !== 'object') throw new Error(tr('La respuesta no contiene la configuración de la aplicación'));
          apply(snapshot);
          showSettings(snapshot.settings);
        });
      })
      .catch(function (error) {
        toast(tr('No se pudo abrir la configuración: ') + (error.name === 'AbortError' ? tr('la aplicación tardó demasiado en responder') : error.message || tr('no se recibió una respuesta válida')), 'error');
      })
      .then(function () {
        clearTimeout(timer); settingsOpening = false; button.disabled = false; attr(button, 'aria-busy', null);
      });
  }

  function networkInfo() {
    var network = $('#setting-network');
    var hint = network.value === 'local'
      ? tr('Solo para dispositivos de tu red. Usa HTTP sin cifrado en una red de confianza.')
      : tr('El enlace se creará a través de ') + selectedProvider('setting-provider').name + '.';
    txt($('#network-info'), network.disabled ? tr('Deja de compartir para cambiar el tipo de enlace.') : hint);
  }

  function showSettings(settings) {
    var share = state.share || {};
    $('#setting-network').value = settings.localOnly ? 'local' : 'internet';
    $('#setting-network').disabled = !!(BUSY_SHARE[share.status] || share.lanUrl);
    providerOptions('setting-provider', preferredProvider(settings).id);
    $('#setting-provider-prompt').checked = !hidePrompt(settings);
    networkInfo();
    $('#setting-language').value = settings.language || 'es';
    $('#setting-theme').value = settings.theme === 'dark' ? 'dark' : 'light';
    $('#setting-title').value = settings.pageTitle === 'Archivos compartidos' ? tr(settings.pageTitle) : settings.pageTitle || '';
    $('#setting-approval').checked = !!settings.requireApproval;
    $('#setting-uploads').checked = !!settings.uploadsEnabled;
    $('#setting-upload-dir').value = settings.uploadDir || '';
    $('#setting-max-upload').value = settings.maxUploadMB || 100;
    $('#setting-password').value = '';
    passwordChanged = false; passwordCleared = false;
    txt($('#password-change-hint'), '');
    txt($('#page-password-status'), settings.pagePasswordSet ? tr('Contraseña establecida') : tr('Sin contraseña'));
    show($('#clear-page-password'), !!settings.pagePasswordSet);
    inlineError($('#settings-error'), '');
    showSettingsTab(settingsTab, false);
    dialogOpen($('#settings-dialog'));
  }

  function renderHistory() {
    var history = state && Array.isArray(state.history) ? state.history : [];
    var query = String($('#history-search').value || '').trim().toLowerCase();
    var filtered = history.filter(function (visitor) { return !query || [visitor.name, visitor.ip, visitor.label].join(' ').toLowerCase().indexOf(query) >= 0; });
    var list = $('#history-list');
    var signature = JSON.stringify([query, history.length, filtered]);
    if (signature === list.__signature) return;
    list.__signature = signature;
    list.replaceChildren();
    txt($('#history-count'), history.length + ' ' + plural(history.length, tr('visitante guardado'), tr('visitantes guardados')));
    show($('#history-empty'), filtered.length === 0);
    txt($('#history-empty'), query ? tr('No hay visitantes que coincidan.') : tr('Todavía no hay visitas.'));
    filtered.forEach(function (visitor) {
      var row = el('li', 'history-row'), main = el('div', 'history-main');
      var person = el('div', 'history-person'); person.appendChild(el('strong', '', visitor.name || visitor.ip));
      if (visitor.blocked) person.appendChild(el('span', 'blocked-label', tr('Bloqueado')));
      person.appendChild(el('small', '', join([visitor.name ? visitor.ip : '', visitor.label])));
      var actions = el('div', 'history-actions');
      function action(label, callback, danger) { var button = el('button', 'btn btn-sm btn-ghost' + (danger ? ' is-danger' : ''), label); button.type = 'button'; button.addEventListener('click', callback); actions.appendChild(button); }
      action(tr('Nombre'), function () { renameVisitor(visitor); });
      action(visitor.blocked ? tr('Desbloquear') : tr('Bloquear'), function () { blockVisitor(visitor); });
      action(tr('Borrar'), function () { deleteHistory(visitor); }, true);
      main.appendChild(person); main.appendChild(actions); row.appendChild(main);
      var last = visitor.lastSeen ? new Date(visitor.lastSeen).toLocaleString(locale, { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' }) : '';
      row.appendChild(el('p', 'history-stats', join([nfmt(visitor.visits) + ' ' + plural(visitor.visits, tr('visita'), tr('visitas')), nfmt(visitor.downloads) + ' ' + plural(visitor.downloads, tr('descarga'), tr('descargas')), visitor.bytesText || fmtBytes(visitor.bytes), last])));
      list.appendChild(row);
    });
  }

  function renderRequests(requests) {
    requests = Array.isArray(requests) ? requests.filter(function (request) { return request.status === 'pending'; }) : [];
    var list = $('#request-list');
    show($('#request-panel'), requests.length > 0);
    txt($('#request-count'), requests.length);
    var next = Object.create(null), fresh = [];
    requests.forEach(function (request) { next[request.id] = true; if (!seenRequests[request.id]) fresh.push(request); });
    if (fresh.length && didSeeRequests) E.stage.scrollTop = 0;
    if (fresh.length && didSeeRequests) toast(fresh.length === 1 ? tr('Nueva solicitud de acceso de ') + (fresh[0].name || fresh[0].ip) : fresh.length + tr(' nuevas solicitudes de acceso'));
    seenRequests = next; didSeeRequests = true;
    syncList(list, requests, function () { return el('li', 'request-row'); }, function (row, request) {
      var key = join([request.name, request.ip, request.label]);
      if (key === row.__requestKey) return;
      row.__requestKey = key;
      row.replaceChildren();
      var person = el('div', 'request-person'); person.appendChild(el('strong', '', request.name || request.ip));
      person.appendChild(el('small', '', join([request.name ? request.ip : '', request.label]))); row.appendChild(person);
      function respond(accept) {
        var buttons = row.querySelectorAll('button'); for (var i = 0; i < buttons.length; i++) buttons[i].disabled = true;
        refreshAction('/api/requests/respond', { id: request.id, accept: accept }, accept ? tr('Acceso autorizado') : tr('Solicitud rechazada')).then(function (result) { if (!result.ok) for (var i = 0; i < buttons.length; i++) buttons[i].disabled = false; });
      }
      var deny = el('button', 'btn btn-sm', tr('Rechazar')); deny.type = 'button'; deny.addEventListener('click', function () { respond(false); });
      var allow = el('button', 'btn btn-primary btn-sm', tr('Aceptar')); allow.type = 'button'; allow.addEventListener('click', function () { respond(true); });
      row.appendChild(deny); row.appendChild(allow);
    });
  }

  function renderExtended(snapshot) {
    var settings = snapshot.settings || {};
    if (settings.theme) applyTheme(settings.theme);
    var local = settings.localOnly;
    var receive = settings.uploadsEnabled;
    var hasItems = snapshot.items && snapshot.items.length;
    var security = settings.pagePasswordSet && settings.requireApproval ? tr('Contraseña y aprobación') :
      settings.pagePasswordSet ? tr('Con contraseña') : settings.requireApproval ? tr('Con tu aprobación') : '';
    txt($('#drop-hint'), local
      ? tr('Se creará un enlace HTTP para dispositivos de tu misma red.')
      : tr('Al añadirlos, se creará un enlace público a través de ') + preferredProvider(settings).name + '.');
    txt($('#network-summary'), local ? tr('Solo red local') : tr('Público por internet'));
    attr($('#quick-internet'), 'title', tr('Compartir por internet a través de ') + preferredProvider(settings).name);
    attr($('#quick-local'), 'aria-pressed', local ? 'true' : 'false');
    attr($('#quick-internet'), 'aria-pressed', local ? 'false' : 'true');
    cls($('#quick-receive'), 'active', receive);
    cls($('#quick-security'), 'active', !!security);
    txt($('#access-summary'), security || tr('Cualquiera con el enlace'));
    txt($('#receive-summary'), receive ? tr('Activado') : tr('Desactivado'));
    txt($('#security-summary'), security || tr('Acceso con enlace'));
    cls($('#active-receive'), 'is-enabled', receive);
    attr($('#active-receive'), 'title', receive ? tr('Recepción activada') : tr('Recepción desactivada'));
    show($('#btn-receive'), !!receive);
    show(E.btnClear, !!hasItems);
    show($('#items-none'), !hasItems);
    if (!hasItems && clearArmed) disarmClear();
    txt($('#items-none'), receive ? tr('Los archivos que recibas aparecerán aquí.') : tr('Añade archivos o carpetas para compartirlos.'));
    renderRequests(snapshot.requests);
    if ($('#settings-dialog').open && settingsTab === 'history') renderHistory();
  }

  function bindExtended() {
    bindProviderDialog();
    $('#btn-settings').addEventListener('click', function () { openSettings('general'); });
    $('#setting-network').addEventListener('change', networkInfo);
    $('#setting-provider').addEventListener('change', networkInfo);
    var shortcuts = document.querySelectorAll('[data-open]');
    for (var k = 0; k < shortcuts.length; k++) {
      shortcuts[k].addEventListener('click', function () { openSettings(this.dataset.open); });
    }
    var addButtons = document.querySelectorAll('[data-act]');
    var mac = /Mac/i.test(navigator.userAgent);
    for (var j = 0; j < addButtons.length; j++) {
      var folder = addButtons[j].dataset.act === 'add-folder';
      var key = (mac ? '⌘' : 'Ctrl + ') + (folder ? (mac ? '⇧' : tr('Mayús + ')) : '') + 'O';
      addButtons[j].title = (folder ? tr('Añadir carpeta') : tr('Añadir archivos')) + ' (' + key + ')';
      attr(addButtons[j], 'aria-keyshortcuts', (mac ? 'Meta+' : 'Control+') + (folder ? 'Shift+' : '') + 'O');
    }
    function quickNetwork(local) {
      if (!state || !state.settings || !!state.settings.localOnly === local) return;
      var buttons = [$('#quick-local'), $('#quick-internet')];
      buttons.forEach(function (b) { b.disabled = true; });
      refreshAction('/api/settings', {localOnly: local}).then(function () {
        buttons.forEach(function (b) { b.disabled = false; });
      });
    }
    $('#quick-local').addEventListener('click', function () { quickNetwork(true); });
    $('#quick-internet').addEventListener('click', function () { quickNetwork(false); });
    $('#settings-close').addEventListener('click', function () { dialogClose($('#settings-dialog')); });
    $('#settings-cancel').addEventListener('click', function () { dialogClose($('#settings-dialog')); });
    $('#btn-theme').addEventListener('click', function () {
      var theme = document.documentElement.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
      refreshAction('/api/settings', { theme: theme }).then(function (result) { if (result.ok) applyTheme(theme); });
    });
    $('#btn-receive').addEventListener('click', function () {
      var button = this;
      button.disabled = true;
      refreshAction('/api/share/start').then(function () { button.disabled = false; });
    });
    $('#setting-password').addEventListener('input', function () {
      passwordChanged = true; passwordCleared = false;
      txt($('#password-change-hint'), this.value ? tr('La contraseña cambiará al guardar.') : '');
    });
    $('#clear-page-password').addEventListener('click', function () { passwordChanged = true; passwordCleared = true; $('#setting-password').value = ''; txt($('#password-change-hint'), tr('Se quitará la contraseña al guardar.')); });
    $('#history-search').addEventListener('input', renderHistory);
    $('#browse-upload-folder').addEventListener('click', function () {
      var button = this; button.disabled = true;
      post('/api/settings/upload-folder').then(function (result) { button.disabled = false; if (!result.ok) inlineError($('#settings-error'), result.error); else if (result.data && result.data.path) $('#setting-upload-dir').value = result.data.path; });
    });
    var tabs = document.querySelectorAll('[data-settings-tab]');
    for (var i = 0; i < tabs.length; i++) {
      tabs[i].addEventListener('click', function () { showSettingsTab(this.dataset.settingsTab, false); });
      tabs[i].addEventListener('keydown', function (event) {
        if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight' && event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return;
        event.preventDefault(); var index = Array.prototype.indexOf.call(tabs, this), direction = event.key === 'ArrowLeft' || event.key === 'ArrowUp' ? -1 : 1;
        showSettingsTab(tabs[(index + direction + tabs.length) % tabs.length].dataset.settingsTab, true);
      });
    }
    $('#settings-form').addEventListener('submit', function (event) {
      event.preventDefault();
      if ($('#settings-save').disabled) return;
      var maximum = Number($('#setting-max-upload').value);
      function invalid(tab, field, message) {
        showSettingsTab(tab, false);
        inlineError($('#settings-error'), message);
        $(field).focus();
      }
      if (!Number.isInteger(maximum) || maximum < 1 || maximum > 102400) {
        invalid('receiving', '#setting-max-upload', tr('Introduce un valor entre 1 y 102400 MB.'));
        return;
      }
      if (!$('#setting-title').value.trim()) {
        invalid('general', '#setting-title', tr('Escribe un título para la página.'));
        return;
      }
      if (!$('#setting-upload-dir').value.trim()) {
        invalid('receiving', '#setting-upload-dir', tr('Elige una carpeta de destino.'));
        return;
      }
      var patch = { language: $('#setting-language').value, theme: $('#setting-theme').value, pageTitle: $('#setting-title').value.trim(), requireApproval: $('#setting-approval').checked, uploadsEnabled: $('#setting-uploads').checked, uploadDir: $('#setting-upload-dir').value.trim(), maxUploadMB: maximum };
      if (state.settings.pageTitle === 'Archivos compartidos' && patch.pageTitle === tr('Archivos compartidos')) {
        patch.pageTitle = 'Archivos compartidos';
      }
      if (!$('#setting-network').disabled) patch.localOnly = $('#setting-network').value === 'local';
      patch.provider = selectedProvider('setting-provider').id;
      patch.hideProviderPrompt = !$('#setting-provider-prompt').checked;
      // Erasing an unfinished draft must not silently remove an existing password.
      if (passwordCleared) patch.pagePassword = '';
      else if (passwordChanged && $('#setting-password').value) patch.pagePassword = $('#setting-password').value;
      $('#settings-save').disabled = true; inlineError($('#settings-error'), '');
      post('/api/settings', patch).then(function (result) {
        $('#settings-save').disabled = false;
        if (!result.ok) { inlineError($('#settings-error'), result.error); return; }
        if (patch.language !== locale) { window.location.reload(); return; }
        state.settings.provider = patch.provider;
        state.settings.hideProviderPrompt = patch.hideProviderPrompt;
        applyTheme(patch.theme); dialogClose($('#settings-dialog')); toast(tr('Configuración guardada'), 'ok'); loadState();
      });
    });
    $('#settings-dialog').addEventListener('close', function () {
      $('#setting-password').value = '';
      $('#history-search').value = '';
    });
    $('#edit-dialog').addEventListener('close', function () { $('#edit-input').value = ''; });
    $('#edit-cancel').addEventListener('click', function () { dialogClose($('#edit-dialog')); if (editReturnFocus && editReturnFocus.focus) editReturnFocus.focus(); });
    $('#edit-form').addEventListener('submit', function (event) {
      event.preventDefault(); if (!editAction) return;
      var version = editVersion;
      $('#edit-submit').disabled = true; inlineError($('#edit-error'), '');
      editAction($('#edit-input').value).then(function (result) {
        if (version !== editVersion) return;
        $('#edit-submit').disabled = false;
        if (!result.ok) { inlineError($('#edit-error'), result.error); return; }
        dialogClose($('#edit-dialog')); loadState(); toast(tr('Cambios guardados'), 'ok');
        if (editReturnFocus && editReturnFocus.focus) editReturnFocus.focus();
      });
    });
    document.addEventListener('pointerdown', function (event) { var menu = $('#item-menu'); if (!menu.hidden && !menu.contains(event.target)) closeItemMenu(false); });
    window.addEventListener('resize', function () { closeItemMenu(false); });
    E.stage.addEventListener('scroll', function () { closeItemMenu(false); }, { passive: true });
    $('#item-menu').addEventListener('keydown', function (event) {
      var buttons = this.querySelectorAll('button'), index = Array.prototype.indexOf.call(buttons, document.activeElement);
      if (event.key === 'Escape') { event.preventDefault(); closeItemMenu(true); }
      else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') { event.preventDefault(); buttons[(index + (event.key === 'ArrowDown' ? 1 : -1) + buttons.length) % buttons.length].focus(); }
      else if (event.key === 'Home' || event.key === 'End') { event.preventDefault(); buttons[event.key === 'Home' ? 0 : buttons.length - 1].focus(); }
      else if (event.key === 'Tab') closeItemMenu(false);
    });
  }


  function boot() {
    if (/Mac|iPhone|iPad/i.test(navigator.userAgent || '')) {
      document.documentElement.classList.add('is-mac');
      $('#btn-hide').title = tr('Ocultar ventana. También puedes soltar archivos en el icono de la barra de menús.');
    }
    cache();
    bind();
    bindExtended();
    bindDnd();
    paintClear();
    paintCopy();
    paintAddButtons();

    /* The HTML already shows the add controls while the first state loads.
       Initialise the empty state as well if the backend is slow. */
    setTimeout(function () { if (!gotState) apply({ items: [] }); }, 1200);

    loadState().then(connect);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', boot);
  } else {
    boot();
  }
})();
