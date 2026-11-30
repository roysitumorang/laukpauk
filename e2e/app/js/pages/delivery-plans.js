import { durationToMinutes, fromTime, minutesToDuration, timeOfDay, toTimeInput } from '../format.js';
import { html } from '../ui.js';
import { crudPage, numberField, toggleBlocks } from './crud.js';

export const WEEKDAYS = [
  { value: 1, label: 'Senin – Kamis' },
  { value: 5, label: 'Jumat' },
  { value: 6, label: 'Sabtu' },
  { value: 0, label: 'Minggu' },
];

const DAYS = [
  { key: 'same_day', label: 'Hari yang sama' },
  { key: 'next_day', label: 'Besok' },
  { key: 'next_two_day', label: 'Lusa' },
];

const range = (from, to) => `${timeOfDay(from)} – ${timeOfDay(to)}`;

function timeField(name, label, value, feedback) {
  return html`<div class="col-6">
    <label class="form-label" for="f-${name}">${label}</label>
    <input class="form-control" id="f-${name}" name="${name}" type="time" required value="${toTimeInput(value)}">
    <div class="invalid-feedback">${feedback}</div>
  </div>`;
}

export const renderDeliveryPlans = crudPage({
  path: '/v1/seller/delivery_plans',
  title: 'Jadwal Pengiriman',
  noun: 'Jadwal',
  sortBy: 'name',
  rowName: (p) => p.name,
  columns: [
    { label: 'Nama', cell: (p) => html`<span class="fw-medium">${p.name}</span>` },
    { label: 'Hari pesan', cell: (p) => WEEKDAYS.find((w) => w.value === p.weekday)?.label ?? p.weekday },
    { label: 'Jam pesan', cell: (p) => range(p.transaction_window_min, p.transaction_window_max) },
    {
      label: 'Diantar',
      cell: (p) => html`${DAYS.filter((d) => p[d.key]).map((d) => html`<div class="small">${d.label}: ${range(p[`${d.key}_window_min`], p[`${d.key}_window_max`])}</div>`)}
        <div class="text-secondary small">tiap ${durationToMinutes(p.delivery_time_interval)} menit</div>`,
    },
  ],
  form: {
    size: 'modal-lg',
    body: (p) => html`
      <div class="row g-3">
        <div class="col-sm-6">
          <label class="form-label" for="planName">Nama</label>
          <input class="form-control" id="planName" name="name" required maxlength="255" value="${p?.name ?? ''}">
          <div class="invalid-feedback">Nama wajib diisi.</div>
        </div>
        <div class="col-sm-6">
          <label class="form-label" for="planWeekday">Untuk pesanan hari</label>
          <select class="form-select" id="planWeekday" name="weekday">
            ${WEEKDAYS.map((w) => html`<option value="${w.value}" ${w.value === (p?.weekday ?? 1) ? 'selected' : ''}>${w.label}</option>`)}
          </select>
        </div>
        ${timeField('transaction_window_min', 'Pesanan masuk dari pukul', p?.transaction_window_min, 'Wajib diisi.')}
        ${timeField('transaction_window_max', 'Sampai pukul', p?.transaction_window_max, 'Wajib diisi, dan setelah jam mulai.')}
        ${numberField({ name: 'delivery_interval_minutes', label: 'Pilihan jam antar tiap', min: 1, value: p ? durationToMinutes(p.delivery_time_interval) : 120, feedback: 'Minimal 1 menit.', help: 'dalam menit, mis. 120 untuk tiap 2 jam', col: 'col-12' })}
        ${DAYS.map((d) => html`
          <div class="col-12 border-top pt-3">
            <div class="form-check form-switch">
              <input class="form-check-input" id="f-${d.key}" name="${d.key}" type="checkbox" role="switch" ${p?.[d.key] ? 'checked' : ''}>
              <label class="form-check-label" for="f-${d.key}">Antar ${d.label.toLowerCase()}</label>
            </div>
          </div>
          <div class="col-12" data-when="${d.key}"><div class="row g-3">
            ${timeField(`${d.key}_window_min`, 'Antar dari pukul', p?.[`${d.key}_window_min`], 'Wajib diisi.')}
            ${timeField(`${d.key}_window_max`, 'Sampai pukul', p?.[`${d.key}_window_max`], 'Wajib diisi, dan setelah jam mulai.')}
          </div></div>`)}
        <div class="col-12"><div class="invalid-feedback d-block d-none" id="planDaysFeedback">Pilih minimal satu hari pengantaran.</div></div>
      </div>`,
    onOpen: (form) => {
      toggleBlocks(form);
      const check = () => {
        for (const prefix of ['transaction', ...DAYS.map((d) => d.key)]) {
          const min = form.elements[`${prefix}_window_min`];
          const max = form.elements[`${prefix}_window_max`];
          max.setCustomValidity(!max.disabled && min.value && max.value && max.value <= min.value ? 'tidak setelah jam mulai' : '');
        }
        const none = !DAYS.some((d) => form.elements[d.key].checked);
        form.elements.same_day.setCustomValidity(none ? 'pilih minimal satu' : '');
        form.querySelector('#planDaysFeedback').classList.toggle('d-none', !none || !form.classList.contains('was-validated'));
      };
      form.addEventListener('input', check);
      form.addEventListener('change', check);
      form.addEventListener('submit', check, true);
      check();
    },
    values: (form, values) => {
      const body = {
        name: values.name,
        weekday: Number(values.weekday),
        transaction_window_min: fromTime(values.transaction_window_min),
        transaction_window_max: fromTime(values.transaction_window_max),
        delivery_time_interval: minutesToDuration(values.delivery_interval_minutes),
      };
      for (const d of DAYS) {
        body[d.key] = values[d.key];
        body[`${d.key}_window_min`] = values[d.key] ? fromTime(values[`${d.key}_window_min`]) : null;
        body[`${d.key}_window_max`] = values[d.key] ? fromTime(values[`${d.key}_window_max`]) : null;
      }
      return body;
    },
  },
});
