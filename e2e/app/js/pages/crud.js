// A list page with search, pagination, and add/edit/delete in a modal, for the simpler seller resources.
import { api } from '../api.js';
import { currentQuery, setQuery } from '../router.js';
import {
  $, confirmDialog, debounce, fileOf, formModal, formValues, html, loading, mount, onPageClick,
  pageError, pagination, photo, raw, runAction, toast,
} from '../ui.js';

/**
 * @param {object} cfg
 * @param {string} cfg.path API path, e.g. "/v1/seller/banners"
 * @param {string} [cfg.listPath] API path for the list, when it differs from cfg.path
 * @param {(query: URLSearchParams) => object} [cfg.listQuery] extra list parameters from the page's query
 * @param {(query: URLSearchParams) => unknown} [cfg.header] content between the heading and the list, e.g. tabs
 * @param {(row) => boolean} [cfg.editable] whether a row can be edited and deleted (default: always)
 * @param {string} [cfg.addLabel] add button text (default "Tambah <noun>")
 * @param {boolean} [cfg.readOnly] list only: no add, edit or delete
 * @param {string} cfg.title page heading
 * @param {string} cfg.noun capitalised name for buttons and toasts, e.g. "Banner"
 * @param {boolean} [cfg.search] show a search box (default true)
 * @param {string} [cfg.sortBy] sort_by for the list
 * @param {{label: string, className?: string, cell: (row) => unknown}[]} cfg.columns
 * @param {(row) => string} cfg.rowName how a row is named in confirmations and labels
 * @param {(row) => unknown} [cfg.rowActions] extra buttons before edit/delete (with data-action="…")
 * @param {(action: string, row, button: HTMLElement) => Promise<boolean>} [cfg.onAction] handles them; true reloads
 * @param {object} cfg.form
 * @param {(row) => unknown} cfg.form.body form fields; row is undefined when adding
 * @param {string} [cfg.form.size]
 * @param {(form: HTMLFormElement, row) => void} [cfg.form.onOpen]
 * @param {(form: HTMLFormElement, values: object, row) => object} [cfg.form.values] request body from the form
 * @param {{required?: boolean}} [cfg.form.photo] the form has a photo, uploaded after saving
 */
export function crudPage(cfg) {
  const search = cfg.search !== false;
  const lower = cfg.noun.charAt(0).toLowerCase() + cfg.noun.slice(1);

  async function render(params, query, isCurrent) {
    loading();
    const q = search ? query.get('q') || '' : '';
    const page = Number(query.get('page')) || 1;
    let data;
    try {
      data = await api.list(cfg.listPath ?? cfg.path, { q, page, limit: 25, sort_by: cfg.sortBy, ...(cfg.listQuery?.(query) ?? {}) });
    } catch (error) {
      if (isCurrent()) pageError(error, () => render(params, currentQuery(), isCurrent));
      return;
    }
    if (!isCurrent()) return;
    const rows = data?.rows ?? [];
    const addId = `add-${lower.replace(/\W+/g, '-')}`;

    const root = mount(html`
      <div class="d-flex flex-wrap justify-content-between align-items-center gap-2 mb-3">
        <h1 class="h3 mb-0">${cfg.title}</h1>
        ${cfg.readOnly ? '' : html`<button class="btn btn-success" id="${addId}" type="button"><i class="fa-solid fa-plus me-1"></i>${cfg.addLabel ?? `Tambah ${lower}`}</button>`}
      </div>
      ${cfg.header ? cfg.header(query) : ''}
      <div class="card shadow-sm">
        <div class="card-body">
          ${search ? html`<div class="input-group mb-3 search-box">
            <span class="input-group-text"><i class="fa-solid fa-magnifying-glass"></i></span>
            <input class="form-control" id="search" type="search" placeholder="Cari ${lower}" value="${q}" aria-label="Cari ${lower}">
          </div>` : ''}
          ${rows.length === 0
            ? html`<p class="text-secondary text-center py-4 mb-0">${q ? `Tidak ada ${lower} yang cocok.` : `Belum ada ${lower}.`}</p>`
            : html`<div class="table-responsive"><table class="table table-hover align-middle mb-3">
              <thead><tr>${cfg.columns.map((c) => html`<th class="${c.className ?? ''}">${c.label}</th>`)}<th class="table-actions"></th></tr></thead>
              <tbody>${rows.map((row) => html`<tr>
                ${cfg.columns.map((c) => html`<td class="${c.className ?? ''}">${c.cell(row)}</td>`)}
                <td class="table-actions text-nowrap">
                  ${cfg.rowActions ? cfg.rowActions(row) : ''}
                  ${cfg.readOnly || (cfg.editable && !cfg.editable(row)) ? '' : html`
                  <button class="btn btn-sm btn-outline-secondary" data-edit="${row.id}" type="button" aria-label="Ubah ${cfg.rowName(row)}"><i class="fa-solid fa-pen"></i></button>
                  <button class="btn btn-sm btn-outline-danger" data-delete="${row.id}" type="button" aria-label="Hapus ${cfg.rowName(row)}"><i class="fa-solid fa-trash"></i></button>`}
                </td></tr>`)}</tbody></table></div>`}
          <div id="pager">${pagination(data?.info)}</div>
        </div>
      </div>`);

    const reload = () => render(params, currentQuery(), isCurrent);
    if (search) $('#search').addEventListener('input', debounce((event) => setQuery({ q: event.target.value.trim(), page: '' })));
    onPageClick($('#pager'), (n) => setQuery({ page: n }));
    $(`#${addId}`)?.addEventListener('click', async () => {
      if (await openForm()) reload();
    });
    root.addEventListener('click', async (event) => {
      const button = event.target.closest('[data-edit],[data-delete],[data-action]');
      if (!button) return;
      const row = rows.find((r) => r.id === (button.dataset.edit || button.dataset.delete || button.dataset.id));
      if (!row) return;
      if (button.dataset.edit) {
        if (await openForm(row)) reload();
      } else if (button.dataset.delete) {
        const ok = await confirmDialog({
          title: `Hapus ${lower}?`,
          body: html`${cfg.noun} <strong>${cfg.rowName(row)}</strong> akan dihapus.`,
          confirmText: 'Hapus',
        });
        if (ok && (await runAction(button, () => api.del(`${cfg.path}/${row.id}`), `${cfg.noun} dihapus.`)) !== undefined) reload();
      } else if (cfg.onAction && (await cfg.onAction(button.dataset.action, row, button))) {
        reload();
      }
    });
  }

  function openForm(row) {
    const editing = Boolean(row);
    const f = cfg.form;
    const photoField = f.photo ? html`
      <div class="mt-3">
        <label class="form-label" for="crudPhoto">Foto ${editing ? html`<span class="text-secondary small">(kosongkan jika tidak diganti)</span>` : ''}</label>
        ${editing ? html`<div class="mb-2">${photo(row.photo, cfg.rowName(row), 'thumb-lg')}</div>` : raw('')}
        <input class="form-control" id="crudPhoto" name="photo" type="file" accept="image/jpeg,image/png,image/webp" ${f.photo.required && !editing ? 'required' : ''}>
        <div class="invalid-feedback">Foto wajib dipilih.</div>
        <div class="form-text">JPG, PNG, atau WEBP, maksimal 4 MB.</div>
      </div>` : '';
    return formModal({
      title: `${editing ? 'Ubah' : 'Tambah'} ${lower}`,
      size: f.size ?? '',
      body: html`${f.body(row)}${photoField}`,
      onOpen: f.onOpen ? (form) => f.onOpen(form, row) : undefined,
      onSubmit: async (form) => {
        const fields = formValues(form);
        const values = f.values ? f.values(form, fields, row) : fields;
        const file = f.photo ? fileOf(form) : null;
        let saved;
        try {
          saved = editing
            ? await api.save('PUT', `${cfg.path}/${row.id}`, values, file)
            : await api.save('POST', cfg.path, values, file);
        } catch (error) {
          if (!error.saved) throw error;
          // the record itself was saved; only the photo upload failed
          toast(`${cfg.noun} disimpan, tetapi foto gagal diunggah: ${error.message}`, 'warning');
          return error.saved;
        }
        toast(`${cfg.noun} ${editing ? 'diperbarui' : 'ditambahkan'}.`);
        return saved ?? true;
      },
    });
  }

  return render;
}

// Shows the fields inside each [data-when="name"] block only while the checkbox `name` is on, and disables them
// otherwise so they are neither validated nor sent.
export function toggleBlocks(form) {
  const update = () => {
    for (const block of form.querySelectorAll('[data-when]')) {
      const on = form.elements[block.dataset.when]?.checked;
      block.classList.toggle('d-none', !on);
      for (const input of block.querySelectorAll('input,select,textarea')) input.disabled = !on;
    }
  };
  form.addEventListener('change', update);
  update();
}

// A number field with Bootstrap validation feedback.
export function numberField({ name, label, value, min = 0, step = 1, feedback, help, col = 'col-sm-6', prefix }) {
  const id = `f-${name}`;
  return html`<div class="${col}">
    <label class="form-label" for="${id}">${label}</label>
    ${prefix ? html`<div class="input-group has-validation"><span class="input-group-text">${prefix}</span>` : ''}
    <input class="form-control" id="${id}" name="${name}" type="number" min="${min}" step="${step}" required value="${value ?? ''}">
    <div class="invalid-feedback">${feedback ?? `Minimal ${min}.`}</div>
    ${prefix ? raw('</div>') : ''}
    ${help ? html`<div class="form-text">${help}</div>` : ''}
  </div>`;
}
