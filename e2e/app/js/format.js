const rupiahFormat = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });
const numberFormat = new Intl.NumberFormat('id-ID');
const dateTimeFormat = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' });
const timeFormat = new Intl.DateTimeFormat('id-ID', { hour: '2-digit', minute: '2-digit' });

export const rupiah = (value) => rupiahFormat.format(Number(value) || 0);
export const number = (value) => numberFormat.format(Number(value) || 0);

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
