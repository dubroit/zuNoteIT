(() => {
'use strict';

/* ---------- tiny helpers ---------- */

const $ = (s, r = document) => r.querySelector(s);
const SVGNS = 'http://www.w3.org/2000/svg';
const el = (tag, cls, text) => {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text != null) e.textContent = text;
  return e;
};
const icon = (name) => {
  const s = document.createElementNS(SVGNS, 'svg');
  s.setAttribute('class', 'ic');
  s.setAttribute('aria-hidden', 'true');
  const u = document.createElementNS(SVGNS, 'use');
  u.setAttribute('href', '#i-' + name);
  s.appendChild(u);
  return s;
};
const store = {
  get(k) { try { return localStorage.getItem(k); } catch (e) { return null; } },
  set(k, v) { try { localStorage.setItem(k, v); } catch (e) { /* private mode */ } },
};

/* ---------- translations ---------- */

const I18N = {
  en: {
    noDevice: 'No other device connected', oneDevice: '{a} connected', manyDevices: '{a} and {n} more connected',
    offline: 'Connection lost. Reconnecting…',
    unpaired: 'This device is no longer paired. Scan the QR code on your computer again.',
    note: 'Note', notePh: 'Type or paste here. It shows up on your other devices as you write.',
    copy: 'Copy', paste: 'Paste', clear: 'Clear', mono: 'Monospace',
    copied: 'Copied', copyFail: 'Could not copy. Select the text and copy it by hand.',
    cleared: 'Note cleared', undo: 'Undo', pasteFail: 'Could not read the clipboard. Paste with a long press instead.',
    editedBy: 'Edited on {who}, {when}', editedYou: 'Edited here, {when}', syncFail: 'Not synced. Retrying…',
    files: 'Files', send: 'Send files', deleteAll: 'Delete all',
    deleteAllConfirm: 'Delete all {n} files from the zuNoteIT folder? This cannot be undone.',
    deleteOne: 'Delete', deleteConfirm: 'Delete {name}? This cannot be undone.', deleted: 'Deleted',
    download: 'Download', emptyFiles: 'No files yet',
    emptyHintPc: 'Drop files anywhere on this page, paste a screenshot with Ctrl+V, or press Send files.',
    emptyHintPhone: 'Press Send files to share photos and documents with your computer.',
    dropHere: 'Drop files to send', sending: 'Sending {name}', failed: 'Could not send', tooBig: 'File is larger than the server limit',
    cancel: 'Cancel', pairTitle: 'Connect your phone',
    pairText: 'Join the same Wi-Fi as this computer, then point your camera at the code.',
    pairNote: 'Everything stays on your network.', showQR: 'Show QR code', hideQR: 'Hide QR code',
    language: 'Language', openFolder: 'Open folder', copyLink: 'Copy link', linkCopied: 'Link copied',
    noNet: 'No network address found. Connect this computer to Wi-Fi or Ethernet.', justNow: 'just now',
  },
  ru: {
    noDevice: 'Другие устройства не подключены', oneDevice: '{a} подключён', manyDevices: '{a} и ещё {n} подключены',
    offline: 'Связь потеряна. Подключаюсь заново…',
    unpaired: 'Это устройство больше не сопряжено. Отсканируйте QR-код на компьютере ещё раз.',
    note: 'Заметка', notePh: 'Пишите или вставляйте текст здесь. Он сразу появится на других устройствах.',
    copy: 'Копировать', paste: 'Вставить', clear: 'Очистить', mono: 'Моноширинный',
    copied: 'Скопировано', copyFail: 'Не удалось скопировать. Выделите текст и скопируйте вручную.',
    cleared: 'Заметка очищена', undo: 'Отменить', pasteFail: 'Не удалось прочитать буфер обмена. Вставьте долгим нажатием.',
    editedBy: 'Изменено на устройстве {who}, {when}', editedYou: 'Изменено здесь, {when}', syncFail: 'Не синхронизировано. Пробую снова…',
    files: 'Файлы', send: 'Отправить файлы', deleteAll: 'Удалить все',
    deleteAllConfirm: 'Удалить все файлы ({n}) из папки zuNoteIT? Это нельзя отменить.',
    deleteOne: 'Удалить', deleteConfirm: 'Удалить {name}? Это нельзя отменить.', deleted: 'Удалено',
    download: 'Скачать', emptyFiles: 'Файлов пока нет',
    emptyHintPc: 'Перетащите файлы на страницу, вставьте скриншот через Ctrl+V или нажмите «Отправить файлы».',
    emptyHintPhone: 'Нажмите «Отправить файлы», чтобы передать фото и документы на компьютер.',
    dropHere: 'Отпустите, чтобы отправить', sending: 'Отправляю {name}', failed: 'Не удалось отправить', tooBig: 'Файл больше лимита сервера',
    cancel: 'Отмена', pairTitle: 'Подключите телефон',
    pairText: 'Подключите его к той же сети Wi-Fi, что и этот компьютер, и наведите камеру на код.',
    pairNote: 'Всё остаётся в вашей сети.', showQR: 'Показать QR-код', hideQR: 'Скрыть QR-код',
    language: 'Язык', openFolder: 'Открыть папку', copyLink: 'Копировать ссылку', linkCopied: 'Ссылка скопирована',
    noNet: 'Адрес в сети не найден. Подключите компьютер к Wi-Fi или Ethernet.', justNow: 'только что',
  },
  uk: {
    noDevice: 'Інші пристрої не підключені', oneDevice: '{a} підключено', manyDevices: '{a} та ще {n} підключено',
    offline: 'Зв’язок втрачено. Підключаюсь знову…',
    unpaired: 'Цей пристрій більше не з’єднаний. Відскануйте QR-код на комп’ютері ще раз.',
    note: 'Нотатка', notePh: 'Пишіть або вставляйте текст тут. Він одразу з’явиться на інших пристроях.',
    copy: 'Копіювати', paste: 'Вставити', clear: 'Очистити', mono: 'Моноширинний',
    copied: 'Скопійовано', copyFail: 'Не вдалося скопіювати. Виділіть текст і скопіюйте вручну.',
    cleared: 'Нотатку очищено', undo: 'Скасувати', pasteFail: 'Не вдалося прочитати буфер обміну. Вставте довгим натисканням.',
    editedBy: 'Змінено на пристрої {who}, {when}', editedYou: 'Змінено тут, {when}', syncFail: 'Не синхронізовано. Пробую знову…',
    files: 'Файли', send: 'Надіслати файли', deleteAll: 'Видалити всі',
    deleteAllConfirm: 'Видалити всі файли ({n}) з теки zuNoteIT? Це не можна скасувати.',
    deleteOne: 'Видалити', deleteConfirm: 'Видалити {name}? Це не можна скасувати.', deleted: 'Видалено',
    download: 'Завантажити', emptyFiles: 'Файлів ще немає',
    emptyHintPc: 'Перетягніть файли на сторінку, вставте знімок екрана через Ctrl+V або натисніть «Надіслати файли».',
    emptyHintPhone: 'Натисніть «Надіслати файли», щоб передати фото й документи на комп’ютер.',
    dropHere: 'Відпустіть, щоб надіслати', sending: 'Надсилаю {name}', failed: 'Не вдалося надіслати', tooBig: 'Файл більший за ліміт сервера',
    cancel: 'Скасувати', pairTitle: 'Підключіть телефон',
    pairText: 'Підключіть його до тієї ж мережі Wi-Fi, що й цей комп’ютер, і наведіть камеру на код.',
    pairNote: 'Усе залишається у вашій мережі.', showQR: 'Показати QR-код', hideQR: 'Сховати QR-код',
    language: 'Мова', openFolder: 'Відкрити теку', copyLink: 'Копіювати посилання', linkCopied: 'Посилання скопійовано',
    noNet: 'Адресу в мережі не знайдено. Підключіть комп’ютер до Wi-Fi або Ethernet.', justNow: 'щойно',
  },
};
// The person's own choice (language menu) wins over the browser language.
const LANG = (() => {
  const saved = store.get('zunoteit.lang');
  if (saved && I18N[saved]) return saved;
  return (navigator.language || 'en').slice(0, 2).toLowerCase();
})();
const dict = I18N[LANG] || I18N.en;
const t = (k, v) => {
  let s = dict[k] ?? I18N.en[k] ?? k;
  if (v) for (const [a, b] of Object.entries(v)) s = s.replaceAll('{' + a + '}', b);
  return s;
};
document.documentElement.lang = I18N[LANG] ? LANG : 'en';
document.querySelectorAll('[data-i18n]').forEach((n) => { n.textContent = t(n.dataset.i18n); });
document.querySelectorAll('[data-i18n-ph]').forEach((n) => { n.placeholder = t(n.dataset.i18nPh); });
{
  const sel = $('#lang');
  sel.value = I18N[LANG] ? LANG : 'en';
  sel.setAttribute('aria-label', t('language'));
  sel.addEventListener('change', () => { store.set('zunoteit.lang', sel.value); location.reload(); });
}

const rtf = (() => { try { return new Intl.RelativeTimeFormat(LANG, { numeric: 'auto' }); } catch (e) { return null; } })();
function ago(ms) {
  const s = Math.round((Date.now() - ms) / 1000);
  if (s < 45) return t('justNow');
  if (!rtf) return new Date(ms).toLocaleString();
  const m = Math.round(s / 60);
  if (m < 60) return rtf.format(-m, 'minute');
  const h = Math.round(m / 60);
  if (h < 24) return rtf.format(-h, 'hour');
  return rtf.format(-Math.round(h / 24), 'day');
}
function fmtSize(n) {
  if (n < 1024) return n + ' B';
  const u = ['KB', 'MB', 'GB', 'TB'];
  let i = -1;
  do { n /= 1024; i++; } while (n >= 1024 && i < u.length - 1);
  return (n >= 100 || i === 0 ? n.toFixed(0) : n.toFixed(1)) + ' ' + u[i];
}

/* ---------- identity ---------- */

const CID = Array.from(crypto.getRandomValues(new Uint8Array(8)), (b) => b.toString(16).padStart(2, '0')).join('');
const LABEL = (() => {
  const ua = navigator.userAgent;
  if (/iPhone/.test(ua)) return 'iPhone';
  if (/iPad/.test(ua)) return 'iPad';
  if (/Android/.test(ua)) return 'Android';
  if (/Windows/.test(ua)) return 'Windows';
  if (/Macintosh/.test(ua)) return navigator.maxTouchPoints > 1 ? 'iPad' : 'Mac';
  if (/Linux|X11/.test(ua)) return 'Linux';
  return 'Device';
})();

/* ---------- state + API ---------- */

let state = { note: { text: '', rev: 0, by: '', from: '', at: 0 }, files: [], clients: [], local: false, urls: [] };

async function api(method, path, body) {
  const opt = { method, headers: { 'X-Zunoteit': '1' }, credentials: 'same-origin' };
  if (body !== undefined) {
    opt.body = JSON.stringify(body);
    opt.headers['Content-Type'] = 'application/json';
  }
  const r = await fetch(path, opt);
  if (r.status === 401) { showUnpaired(); throw new Error('unpaired'); }
  if (!r.ok) throw new Error((await r.text()) || r.statusText);
  return (r.headers.get('content-type') || '').includes('json') ? r.json() : r.text();
}

function showUnpaired() {
  const b = $('#offline');
  b.textContent = t('unpaired');
  b.hidden = false;
}

/* ---------- toast ---------- */

let toastTimer;
function toast(msg, action) {
  const box = $('#toast');
  box.textContent = '';
  box.appendChild(el('span', '', msg));
  if (action) {
    const b = el('button', '', action.label);
    b.type = 'button';
    b.addEventListener('click', () => { box.hidden = true; action.fn(); });
    box.appendChild(b);
  }
  box.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { box.hidden = true; }, action ? 6000 : 2200);
}

async function copyText(text) {
  try {
    if (navigator.clipboard && window.isSecureContext) { await navigator.clipboard.writeText(text); return true; }
  } catch (e) { /* fall through */ }
  // Plain-HTTP pages (like this one on a LAN address) have no async clipboard API.
  const tmp = document.createElement('textarea');
  tmp.value = text;
  tmp.setAttribute('readonly', '');
  tmp.style.cssText = 'position:fixed;top:0;left:0;width:1px;height:1px;opacity:0';
  document.body.appendChild(tmp);
  tmp.focus();
  tmp.select();
  tmp.setSelectionRange(0, text.length);
  let ok = false;
  try { ok = document.execCommand('copy'); } catch (e) { ok = false; }
  tmp.remove();
  return ok;
}

/* ---------- presence + pairing ---------- */

let pairManual = location.hash === '#qr' ? true : null; // null = decide automatically

function renderPresence() {
  const others = state.clients.filter((c) => c.id !== CID);
  const names = [...new Set(others.map((c) => c.label || '?'))];
  let text;
  if (!others.length) text = t('noDevice');
  else if (names.length === 1 && others.length === 1) text = t('oneDevice', { a: names[0] });
  else text = t('manyDevices', { a: names[0], n: String(others.length - 1) });
  $('#presence').textContent = text;
  $('#link').classList.toggle('paired', others.length > 0);
  renderPair();
}

function pairOpen() {
  const others = state.clients.filter((c) => c.id !== CID).length;
  return pairManual ?? others === 0;
}

function renderPair() {
  $('#tools').hidden = !state.local;
  if (!state.local) { $('#pair').hidden = true; return; }
  const open = pairOpen();
  $('#pair').hidden = !open;
  $('#qrToggle').setAttribute('aria-expanded', String(open));
  $('#qrToggleText').textContent = open ? t('hideQR') : t('showQR');
  if (!open) return;

  const sel = $('#net');
  const urls = state.urls || [];
  if (!urls.length) {
    $('#qr').hidden = true;
    $('#pairUrl').textContent = t('noNet');
    sel.hidden = true;
    $('#copyLink').hidden = true;
    return;
  }
  $('#qr').hidden = false;
  $('#copyLink').hidden = false;
  if (sel.options.length !== urls.length) {
    sel.textContent = '';
    urls.forEach((u, i) => { const o = el('option', '', new URL(u).hostname); o.value = String(i); sel.appendChild(o); });
  }
  sel.hidden = urls.length < 2;
  const i = Math.min(Number(sel.value || 0), urls.length - 1);
  const want = '/api/qr.svg?i=' + i;
  if ($('#qr').getAttribute('src') !== want) $('#qr').setAttribute('src', want);
  $('#pairUrl').textContent = urls[i];
}

$('#qrToggle').addEventListener('click', () => { pairManual = !pairOpen(); renderPair(); });
$('#net').addEventListener('change', renderPair);
$('#copyLink').addEventListener('click', async () => {
  const urls = state.urls || [];
  const u = urls[Math.min(Number($('#net').value || 0), urls.length - 1)];
  if (u && await copyText(u)) toast(t('linkCopied'));
});
$('#openDir').addEventListener('click', () => { api('POST', '/api/open-folder').catch(() => {}); });

/* ---------- the shared note ---------- */

const ta = $('#note');
let dirty = false, sending = false, composing = false, sendTimer = null, retryTimer = null;

function applyRemote(text) {
  const old = ta.value;
  if (old === text) return;
  const focused = document.activeElement === ta;
  const s = ta.selectionStart, e = ta.selectionEnd, top = ta.scrollTop;
  let p = 0;
  const m = Math.min(old.length, text.length);
  while (p < m && old[p] === text[p]) p++;
  let q = 0;
  while (q < m - p && old[old.length - 1 - q] === text[text.length - 1 - q]) q++;
  const delta = text.length - old.length;
  const map = (x) => (x <= p ? x : x >= old.length - q ? x + delta : p);
  ta.value = text;
  ta.scrollTop = top;
  if (focused) ta.setSelectionRange(map(s), map(e));
}

function renderNoteMeta() {
  const n = state.note;
  const sheet = $('#sheet');
  if (!n.at) { $('#noteMeta').textContent = ''; sheet.dataset.by = ''; return; }
  const mine = n.from === CID;
  sheet.dataset.by = mine ? 'you' : 'other';
  $('#noteMeta').textContent = mine
    ? t('editedYou', { when: ago(n.at) })
    : t('editedBy', { who: n.by || '?', when: ago(n.at) });
}

function pulse() {
  const l = $('#link');
  l.classList.remove('pulse');
  void l.getBoundingClientRect();
  l.classList.add('pulse');
}

async function flushNote() {
  if (sending) return;
  sending = true;
  const text = ta.value;
  try {
    const r = await api('PUT', '/api/note', { text, client: CID, label: LABEL });
    state.note = { text, rev: r.rev, by: LABEL, from: CID, at: r.at };
    if (ta.value === text) dirty = false;
    renderNoteMeta();
    pulse();
  } catch (e) {
    if (e.message !== 'unpaired') {
      $('#noteMeta').textContent = t('syncFail');
      clearTimeout(retryTimer);
      retryTimer = setTimeout(flushNote, 2000);
    }
  } finally {
    sending = false;
    if (ta.value !== text && dirty) { clearTimeout(sendTimer); sendTimer = setTimeout(flushNote, 120); }
  }
}

ta.addEventListener('input', () => {
  dirty = true;
  clearTimeout(sendTimer);
  sendTimer = setTimeout(flushNote, 250);
});
ta.addEventListener('compositionstart', () => { composing = true; });
ta.addEventListener('compositionend', () => { composing = false; });

function onRemoteNote(n) {
  state.note = n;
  if (n.from === CID) return;
  if (!dirty && !sending && !composing) applyRemote(n.text);
  renderNoteMeta();
  pulse();
}

$('#copyBtn').addEventListener('click', async () => {
  toast((await copyText(ta.value)) ? t('copied') : t('copyFail'));
});
if (navigator.clipboard && navigator.clipboard.readText && window.isSecureContext) {
  $('#pasteBtn').hidden = false;
  $('#pasteBtn').addEventListener('click', async () => {
    try {
      const txt = await navigator.clipboard.readText();
      const s = ta.selectionStart ?? ta.value.length, e = ta.selectionEnd ?? s;
      ta.setRangeText(txt, s, e, 'end');
      ta.dispatchEvent(new Event('input'));
    } catch (err) { toast(t('pasteFail')); }
  });
}
$('#clearBtn').addEventListener('click', () => {
  const prev = ta.value;
  if (!prev) return;
  ta.value = '';
  ta.dispatchEvent(new Event('input'));
  toast(t('cleared'), { label: t('undo'), fn: () => { ta.value = prev; ta.dispatchEvent(new Event('input')); } });
});
const mono = $('#mono');
mono.checked = store.get('zunoteit.mono') === '1';
ta.classList.toggle('mono', mono.checked);
mono.addEventListener('change', () => { ta.classList.toggle('mono', mono.checked); store.set('zunoteit.mono', mono.checked ? '1' : '0'); });

/* ---------- files ---------- */

const MAX_PREVIEW = 12 * 1024 * 1024;
const fileUrl = (name) => '/f/' + encodeURIComponent(name);

function renderFiles() {
  const files = state.files || [];
  const list = $('#list');
  list.textContent = '';
  for (const f of files) {
    const li = el('li', 'row');

    let thumb;
    if (f.preview && f.size <= MAX_PREVIEW) {
      thumb = el('a', 'thumb');
      thumb.href = fileUrl(f.name) + '?inline=1';
      thumb.target = '_blank';
      thumb.rel = 'noopener';
      const img = el('img');
      img.alt = '';
      img.loading = 'lazy';
      img.decoding = 'async';
      img.src = fileUrl(f.name) + '?inline=1&v=' + f.mtime;
      thumb.appendChild(img);
    } else {
      thumb = el('div', 'thumb');
      thumb.appendChild(icon({ image: 'image', video: 'video', audio: 'audio' }[f.kind] || 'file'));
    }

    const info = el('div', 'info');
    info.appendChild(el('div', 'name', f.name));
    const sub = el('div', 'sub', fmtSize(f.size) + ', ' + ago(f.mtime));
    info.appendChild(sub);

    const dl = el('a', 'icon-btn');
    dl.href = fileUrl(f.name);
    dl.download = f.name;
    dl.title = t('download');
    dl.setAttribute('aria-label', t('download') + ': ' + f.name);
    dl.appendChild(icon('download'));

    const del = el('button', 'icon-btn danger');
    del.type = 'button';
    del.title = t('deleteOne');
    del.setAttribute('aria-label', t('deleteOne') + ': ' + f.name);
    del.appendChild(icon('trash'));
    del.addEventListener('click', async () => {
      if (!confirm(t('deleteConfirm', { name: f.name }))) return;
      try { await api('DELETE', '/api/files?name=' + encodeURIComponent(f.name)); toast(t('deleted')); } catch (e) { /* list refreshes via events */ }
    });

    li.append(thumb, info, dl, del);
    list.appendChild(li);
  }
  $('#fileCount').textContent = files.length ? String(files.length) : '';
  $('#delAll').hidden = files.length < 2;
  const hasUploads = $('#uploads').children.length > 0;
  $('#empty').hidden = files.length > 0 || hasUploads;
  $('#emptyHint').textContent = state.local ? t('emptyHintPc') : t('emptyHintPhone');
}

$('#delAll').addEventListener('click', async () => {
  if (!confirm(t('deleteAllConfirm', { n: String(state.files.length) }))) return;
  try { await api('DELETE', '/api/files?all=1'); toast(t('deleted')); } catch (e) { /* ignore */ }
});

/* uploads: raw bytes, streamed, never re-encoded */

const queue = [];
let active = 0;
const MAX_PARALLEL = 2;

function uploadRow(file) {
  const li = el('li', 'row');
  const thumb = el('div', 'thumb');
  thumb.appendChild(icon('send'));
  const info = el('div', 'info');
  info.appendChild(el('div', 'name', file.name));
  const sub = el('div', 'sub', fmtSize(file.size));
  const bar = el('div', 'bar');
  const fill = el('i');
  bar.appendChild(fill);
  info.append(sub, bar);
  const cancel = el('button', 'icon-btn');
  cancel.type = 'button';
  cancel.title = t('cancel');
  cancel.setAttribute('aria-label', t('cancel') + ': ' + file.name);
  cancel.appendChild(icon('x'));
  li.append(thumb, info, cancel);
  return {
    root: li, cancel,
    set(done, total) { fill.style.width = Math.round((done / total) * 100) + '%'; sub.textContent = fmtSize(done) + ' / ' + fmtSize(total); },
    fail(msg) { sub.textContent = msg; sub.classList.add('err'); bar.remove(); },
  };
}

function sendFiles(list) {
  for (const file of list) {
    const u = { file, row: uploadRow(file), xhr: null };
    u.row.cancel.addEventListener('click', () => {
      const i = queue.indexOf(u);
      if (i >= 0) queue.splice(i, 1);
      if (u.xhr) u.xhr.abort(); else u.row.root.remove();
      renderFiles();
    });
    $('#uploads').prepend(u.row.root);
    queue.push(u);
  }
  renderFiles();
  pump();
}

function pump() {
  while (active < MAX_PARALLEL && queue.length) run(queue.shift());
}

function run(u) {
  active++;
  const x = new XMLHttpRequest();
  u.xhr = x;
  x.open('PUT', '/api/files?name=' + encodeURIComponent(u.file.name));
  x.setRequestHeader('X-Zunoteit', '1');
  x.upload.onprogress = (e) => { if (e.lengthComputable) u.row.set(e.loaded, e.total); };
  const finish = (ok, msg) => {
    active--;
    if (ok) u.row.root.remove();
    else {
      u.row.fail(msg);
      u.row.cancel.onclick = () => { u.row.root.remove(); renderFiles(); };
    }
    api('GET', '/api/files').then((f) => { state.files = f; renderFiles(); }).catch(() => renderFiles());
    pump();
  };
  x.onload = () => {
    if (x.status >= 200 && x.status < 300) finish(true);
    else if (x.status === 401) { showUnpaired(); finish(false, t('failed')); }
    else finish(false, x.status === 413 ? t('tooBig') : t('failed'));
  };
  x.onerror = () => finish(false, t('failed'));
  x.onabort = () => { active--; u.row.root.remove(); pump(); };
  x.send(u.file);
}

const picker = $('#picker');
$('#sendBtn').addEventListener('click', () => picker.click());
picker.addEventListener('change', () => {
  if (picker.files && picker.files.length) sendFiles(Array.from(picker.files));
  picker.value = '';
});

/* drag and drop, and pasted screenshots */

let dragDepth = 0;
const hasFiles = (e) => e.dataTransfer && Array.from(e.dataTransfer.types || []).includes('Files');
window.addEventListener('dragenter', (e) => { if (hasFiles(e)) { e.preventDefault(); dragDepth++; $('#drop').hidden = false; } });
window.addEventListener('dragover', (e) => { if (hasFiles(e)) e.preventDefault(); });
window.addEventListener('dragleave', (e) => { if (hasFiles(e) && --dragDepth <= 0) { dragDepth = 0; $('#drop').hidden = true; } });
window.addEventListener('drop', (e) => {
  if (!hasFiles(e)) return;
  e.preventDefault();
  dragDepth = 0;
  $('#drop').hidden = true;
  if (e.dataTransfer.files.length) sendFiles(Array.from(e.dataTransfer.files));
});
document.addEventListener('paste', (e) => {
  const fs = Array.from((e.clipboardData && e.clipboardData.files) || []);
  if (!fs.length) return;
  e.preventDefault();
  const stamp = new Date().toISOString().replace(/[:T]/g, '-').slice(0, 19);
  sendFiles(fs.map((f, i) => (/^image\.\w+$/i.test(f.name) ? new File([f], `screenshot-${stamp}${fs.length > 1 ? '-' + (i + 1) : ''}.${f.name.split('.').pop()}`, { type: f.type }) : f)));
});

/* ---------- live connection ---------- */

let es = null, offlineTimer = null;

function setOnline(on) {
  const b = $('#offline');
  if (on) {
    clearTimeout(offlineTimer);
    offlineTimer = null;
    if (b.textContent === t('offline')) b.hidden = true;
    return;
  }
  // Show the banner only if we stay offline for a moment; repeated errors must not restart the wait.
  if (offlineTimer) return;
  offlineTimer = setTimeout(() => { offlineTimer = null; b.textContent = t('offline'); b.hidden = false; }, 2500);
}

async function refresh() {
  const s = await api('GET', '/api/state');
  state = s;
  if (!dirty && !sending && !composing) applyRemote(s.note.text);
  renderNoteMeta();
  renderPresence();
  renderFiles();
}

function connect() {
  if (es) es.close();
  es = new EventSource('/api/events?id=' + CID + '&label=' + encodeURIComponent(LABEL));
  es.onopen = () => { setOnline(true); refresh().catch(() => {}); };
  es.onerror = () => { setOnline(false); api('GET', '/api/state').catch(() => {}); };
  es.addEventListener('note', (ev) => onRemoteNote(JSON.parse(ev.data)));
  es.addEventListener('files', (ev) => { state.files = JSON.parse(ev.data); renderFiles(); });
  es.addEventListener('clients', (ev) => { state.clients = JSON.parse(ev.data); renderPresence(); });
}

document.addEventListener('visibilitychange', () => {
  if (document.visibilityState !== 'visible') return;
  refresh().catch(() => {});
  if (!es || es.readyState === 2) connect();
});
window.addEventListener('online', () => { if (!es || es.readyState === 2) connect(); });

setInterval(() => { renderNoteMeta(); if (!document.hidden) renderFiles(); }, 30000);
// Browsers give up on an event stream after some errors (for example a 502 from a proxy); start a new one.
setInterval(() => { if (!document.hidden && (!es || es.readyState === 2)) connect(); }, 5000);

refresh().catch(() => {}).finally(connect);
})();
