// Product search: synonym groups (words a buyer may search for the same thing, e.g. cabai, cabe, lombok) and the
// buyer searches that found nothing, most searched first. Saving a group removes the misses of its words.
import { api } from '../api.js';
import { dateTime, number } from '../format.js';
import { confirmDialog, formModal, html, runAction, toast } from '../ui.js';
import { crudPage } from './crud.js';

const SYNONYMS = '/v1/seller/search_synonyms';
const MISSES = '/v1/seller/search_misses';

const tabs = (active) => html`<ul class="nav nav-tabs mb-3">
  <li class="nav-item"><a class="nav-link ${active === 'synonyms' ? 'active' : ''}" href="#/search-synonyms">Sinonim</a></li>
  <li class="nav-item"><a class="nav-link ${active === 'misses' ? 'active' : ''}" href="#/search-misses">Pencarian tanpa hasil</a></li>
</ul>`;

const wordsField = (words) => html`
  <label class="form-label" for="f-words">Kata</label>
  <input class="form-control" id="f-words" name="words" required value="${(words ?? []).join(', ')}">
  <div class="invalid-feedback">Isi minimal 2 kata, pisahkan dengan koma.</div>
  <div class="form-text">Kata yang dicari pembeli untuk barang yang sama, mis. <em>cabai, cabe, lombok</em>. Pencarian dengan
    salah satunya juga menemukan produk dengan kata lainnya. Satu kata hanya boleh ada di satu kelompok, maksimal 10 kata.</div>`;

const splitWords = (value) => String(value ?? '').split(',').map((w) => w.trim()).filter(Boolean);

// at least 2 different words
function checkWords(form) {
  const check = () => {
    const words = new Set(splitWords(form.words.value).map((w) => w.toLowerCase()));
    form.words.setCustomValidity(words.size < 2 ? 'minimal 2 kata' : '');
  };
  form.words.addEventListener('input', check);
  check();
}

export const renderSearchSynonyms = crudPage({
  path: SYNONYMS,
  title: 'Pencarian Produk',
  noun: 'Sinonim',
  addLabel: 'Tambah sinonim',
  header: () => tabs('synonyms'),
  rowName: (s) => s.words.join(', '),
  columns: [
    { label: 'Kata', cell: (s) => html`${s.words.map((w) => html`<span class="badge text-bg-light border me-1">${w}</span>`)}` },
    { label: 'Diubah', cell: (s) => dateTime(s.updated_at) },
  ],
  form: {
    body: (s) => wordsField(s?.words),
    onOpen: (form) => checkWords(form),
    values: (form, values) => ({ words: splitWords(values.words) }),
  },
});

export const renderSearchMisses = crudPage({
  path: MISSES,
  title: 'Pencarian Produk',
  noun: 'Pencarian',
  readOnly: true,
  header: () => html`${tabs('misses')}<p class="text-secondary small">Kata yang dicari pembeli tetapi tidak menemukan produk.
    Tambahkan produknya, atau jadikan kata itu sinonim dari kata yang sudah ada di nama produk.
    Kata yang tidak dicari lagi selama 90 hari dihapus otomatis.</p>`,
  rowName: (m) => m.keyword,
  columns: [
    { label: 'Kata dicari', cell: (m) => html`<span class="fw-medium">${m.keyword}</span>` },
    { label: 'Dicari', className: 'amount', cell: (m) => html`${number(m.searches)}×` },
    { label: 'Terakhir', cell: (m) => dateTime(m.last_searched_at) },
  ],
  rowActions: (m) => html`
    <button class="btn btn-sm btn-outline-success" data-action="synonym" data-id="${m.id}" type="button" aria-label="Jadikan sinonim ${m.keyword}"><i class="fa-solid fa-link"></i></button>
    <button class="btn btn-sm btn-outline-danger" data-action="dismiss" data-id="${m.id}" type="button" aria-label="Abaikan ${m.keyword}"><i class="fa-solid fa-xmark"></i></button>`,
  onAction: async (action, m, button) => {
    if (action === 'synonym') {
      return Boolean(await formModal({
        title: 'Tambah sinonim',
        body: wordsField([m.keyword]),
        onOpen: (form) => {
          // the keyword first, then the cursor after it for the other words
          const input = form.words;
          input.value = `${m.keyword}, `;
          input.addEventListener('focus', () => input.setSelectionRange(input.value.length, input.value.length), { once: true });
          checkWords(form);
        },
        onSubmit: async (form) => {
          const saved = await api.post(SYNONYMS, { words: splitWords(form.words.value) });
          toast('Sinonim ditambahkan.');
          return saved ?? true;
        },
      }));
    }
    if (action === 'dismiss') {
      const ok = await confirmDialog({
        title: 'Abaikan pencarian?',
        body: html`<strong>${m.keyword}</strong> dihapus dari daftar. Jika dicari lagi tanpa hasil, akan muncul kembali.`,
        confirmText: 'Abaikan',
      });
      return ok && (await runAction(button, () => api.del(`${MISSES}/${m.id}`), 'Pencarian diabaikan.')) !== undefined;
    }
    return false;
  },
});
