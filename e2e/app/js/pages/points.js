// Point earning caps (points a buyer earns for a shopping total) and spending caps (points a buyer may spend).
import { number, rupiah } from '../format.js';
import { html } from '../ui.js';
import { crudPage, numberField } from './crud.js';

function capPage({ path, title, noun, pointsField, pointsLabel }) {
  return crudPage({
    path,
    title,
    noun,
    search: false,
    rowName: (c) => `${rupiah(c.minimum_shopping_cost)} – ${rupiah(c.maximum_shopping_cost)}`,
    columns: [
      { label: 'Total belanja', cell: (c) => html`${rupiah(c.minimum_shopping_cost)} – ${rupiah(c.maximum_shopping_cost)}` },
      { label: pointsLabel, className: 'amount', cell: (c) => html`<span class="fw-medium">${number(c[pointsField])}</span> poin` },
    ],
    form: {
      body: (c) => html`
        <div class="row g-3">
          ${numberField({ name: 'minimum_shopping_cost', label: 'Belanja dari', prefix: 'Rp', min: 1, value: c?.minimum_shopping_cost, feedback: 'Minimal Rp1.' })}
          ${numberField({ name: 'maximum_shopping_cost', label: 'Sampai', prefix: 'Rp', min: 1, value: c?.maximum_shopping_cost, feedback: 'Harus lebih dari batas bawah.' })}
          ${numberField({ name: pointsField, label: pointsLabel, min: 1, value: c?.[pointsField], feedback: 'Minimal 1 poin.', col: 'col-12' })}
        </div>`,
      onOpen: (form) => {
        const check = () => {
          const min = Number(form.minimum_shopping_cost.value);
          const max = Number(form.maximum_shopping_cost.value);
          form.maximum_shopping_cost.setCustomValidity(min && max && max <= min ? 'tidak lebih dari batas bawah' : '');
        };
        form.addEventListener('input', check);
        check();
      },
    },
  });
}

export const renderPointEarningCaps = capPage({
  path: '/v1/seller/point_earning_caps',
  title: 'Poin Didapat',
  noun: 'Aturan poin',
  pointsField: 'earned_points',
  pointsLabel: 'Poin didapat',
});

export const renderPointSpendingCaps = capPage({
  path: '/v1/seller/point_spending_caps',
  title: 'Poin Dipakai',
  noun: 'Batas poin',
  pointsField: 'max_spendable_points',
  pointsLabel: 'Poin maksimal dipakai',
});
