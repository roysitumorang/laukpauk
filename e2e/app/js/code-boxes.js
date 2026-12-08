import { $, $$, html } from './ui.js';

export const CODE_DIGITS = 6;

// the markup of the six code boxes, labelled by legend, with the feedback shown when a digit is missing
export function codeBoxesHtml(legend) {
  return html`
    <fieldset class="mb-3">
      <legend class="form-label fs-6">${legend}</legend>
      <div class="code-boxes">
        ${Array.from({ length: CODE_DIGITS }, (_, i) => html`<input class="form-control code-box" type="text" inputmode="numeric"
          pattern="[0-9]" maxlength="${CODE_DIGITS}" autocomplete="${i === 0 ? 'one-time-code' : 'off'}"
          aria-label="Digit ${i + 1} dari ${CODE_DIGITS}" required>`)}
      </div>
      <div class="text-danger small mt-1 d-none code-feedback">Isi ke-${CODE_DIGITS} digit kode.</div>
    </fieldset>`;
}

// wires the code boxes inside root: typing moves forward, Backspace and the arrows move between boxes, and a
// pasted or autofilled code spreads over the boxes
export function codeBoxes(root) {
  const boxes = $$('.code-box', root);
  const feedback = $('.code-feedback', root);
  const fill = (start, text) => {
    const digits = text.replace(/\D/g, '').slice(0, CODE_DIGITS - start);
    digits.split('').forEach((digit, i) => { boxes[start + i].value = digit; });
    boxes[Math.min(start + digits.length, CODE_DIGITS - 1)].focus();
    feedback.classList.add('d-none');
  };
  boxes.forEach((box, i) => {
    box.addEventListener('input', () => {
      const value = box.value;
      box.value = '';
      fill(i, value);
    });
    box.addEventListener('paste', (event) => {
      event.preventDefault();
      fill(i, event.clipboardData.getData('text'));
    });
    box.addEventListener('keydown', (event) => {
      if (event.key === 'Backspace' && !box.value && i > 0) {
        event.preventDefault();
        boxes[i - 1].value = '';
        boxes[i - 1].focus();
      } else if (event.key === 'ArrowLeft' && i > 0) {
        event.preventDefault();
        boxes[i - 1].focus();
      } else if (event.key === 'ArrowRight' && i < CODE_DIGITS - 1) {
        event.preventDefault();
        boxes[i + 1].focus();
      }
    });
    box.addEventListener('focus', () => box.select());
  });
  return {
    code: () => boxes.map((box) => box.value).join(''),
    focus: () => boxes[0].focus(),
    clear: () => {
      for (const box of boxes) box.value = '';
      boxes[0].focus();
    },
    // shows the feedback and focuses the first empty box when the code is incomplete; answers whether it is complete
    check: () => {
      const complete = boxes.every((box) => box.value);
      feedback.classList.toggle('d-none', complete);
      if (!complete) boxes.find((box) => !box.value).focus();
      return complete;
    },
  };
}
