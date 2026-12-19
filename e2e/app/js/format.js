const rupiahFormat = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });
const numberFormat = new Intl.NumberFormat('id-ID');
const dateTimeFormat = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' });
const timeFormat = new Intl.DateTimeFormat('id-ID', { hour: '2-digit', minute: '2-digit' });

export const rupiah = (value) => rupiahFormat.format(Number(value) || 0);
export const number = (value) => numberFormat.format(Number(value) || 0);

// A phone number to show: "—" for none, a deleted account's placeholder ("deleted:<id>") or an order whose details
// were cleared after the retention period.
export const phone = (value) => (!value || String(value).startsWith('deleted:') ? '—' : value);

function toDate(value) {
  if (!value) return null;
  const date = new Date(value);
  return Number.isNaN(date.getTime()) || date.getFullYear() <= 1 ? null : date;
}

export function dateTime(value) {
  const date = toDate(value);
  return date ? dateTimeFormat.format(date) : '–';
}

export function time(value) {
  const date = toDate(value);
  return date ? timeFormat.format(date) : '–';
}

const pad = (n) => String(n).padStart(2, '0');

// RFC 3339 from the API → value for <input type="datetime-local"> in the browser's time zone.
export function toDatetimeLocal(value) {
  const date = toDate(value);
  if (!date) return '';
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

// A Date → RFC 3339 with the browser's UTC offset, e.g. "2026-11-30T13:05:00+07:00".
function rfc3339(date) {
  const offset = -date.getTimezoneOffset();
  const sign = offset >= 0 ? '+' : '-';
  const abs = Math.abs(offset);
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}${sign}${pad(Math.floor(abs / 60))}:${pad(abs % 60)}`;
}

// <input type="datetime-local"> value → RFC 3339, or null when empty.
export function fromDatetimeLocal(value) {
  if (!value) return null;
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? null : rfc3339(date);
}

// <input type="date"> value → RFC 3339 for the start (or end) of that day, or null when empty.
export function fromDate(value, endOfDay = false) {
  if (!value) return null;
  const date = new Date(`${value}T${endOfDay ? '23:59:59' : '00:00:00'}`);
  return Number.isNaN(date.getTime()) ? null : rfc3339(date);
}

// Go durations from the API ("72h0m0s", "1h30m0s") → hours and minutes for the form, and back.
export function durationToMinutes(value) {
  if (!value) return 0;
  let minutes = 0;
  const re = /(\d+(?:\.\d+)?)(h|m|s|ms|us|µs|ns)/g;
  let match;
  while ((match = re.exec(value))) {
    const n = Number(match[1]);
    if (match[2] === 'h') minutes += n * 60;
    else if (match[2] === 'm') minutes += n;
    else if (match[2] === 's') minutes += n / 60;
  }
  return Math.round(minutes);
}

export const minutesToDuration = (minutes) => `${Math.max(0, Math.round(Number(minutes) || 0))}m`;

const dateFormat = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium' });

export function date(value) {
  const d = toDate(value);
  return d ? dateFormat.format(d) : '–';
}

// RFC 3339 from the API → value for <input type="date"> / <input type="time"> in the browser's time zone.
export function toDateInput(value) {
  const d = toDate(value) ?? (value ? new Date(value) : null);
  if (!d || Number.isNaN(d.getTime())) return '';
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

export function toTimeInput(value) {
  if (!value) return '';
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? '' : `${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

// <input type="time"> value ("HH:MM") → RFC 3339 for that time today, or null when empty. The backend only keeps
// the hour and minute (in the offset sent).
export function fromTime(value) {
  if (!value) return null;
  const d = new Date();
  const [h, m] = value.split(':').map(Number);
  d.setHours(h, m, 0, 0);
  return rfc3339(d);
}

// Time of day from an RFC 3339 value, e.g. "07.30", including values whose date part is 1970-01-01.
export function timeOfDay(value) {
  if (!value) return '–';
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? '–' : timeFormat.format(d);
}
