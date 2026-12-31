function installLocale(locale) {
  'use strict';
  var dictionary = locale.strings || Object.create(null);
  function translate(text) {
    if (!text || typeof text !== 'string') return text;
    var key = text.trim();
    if (!Object.prototype.hasOwnProperty.call(dictionary, key)) return text;
    return text.replace(key, function () { return dictionary[key]; });
  }
  window.fteText = translate;
  // Translate only the initial template, never filenames, names or custom titles.
  var walker = document.createTreeWalker(document, NodeFilter.SHOW_TEXT);
  var node;
  while ((node = walker.nextNode())) {
    if (!/^(SCRIPT|STYLE|NOSCRIPT)$/i.test(node.parentNode.nodeName)) {
      var value = translate(node.nodeValue);
      if (value !== node.nodeValue) node.nodeValue = value;
    }
  }
  ['title', 'placeholder', 'aria-label', 'alt'].forEach(function (attr) {
    document.querySelectorAll('[' + attr + ']').forEach(function (el) {
      el.setAttribute(attr, translate(el.getAttribute(attr)));
    });
  });
  var description = document.querySelector('meta[name=description]');
  if (description) description.content = translate(description.content);
  var visitor = document.getElementById('visitor-language');
  var select = visitor || document.getElementById('setting-language');
  if (!select) return;
  Object.keys(locale.names).sort(function (a, b) {
    return locale.names[a].localeCompare(locale.names[b], locale.language);
  }).forEach(function (code) {
    var option = new Option(locale.names[code], code);
    option.lang = code;
    option.dir = 'auto';
    select.add(option);
  });
  select.value = locale.language;
  if (visitor) visitor.addEventListener('change', function () {
    var url = new URL(location.href);
    url.searchParams.set('lang', visitor.value);
    location.replace(url.href);
  });
}
