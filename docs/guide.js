const used = document.getElementById('used');
const slots = document.querySelectorAll('.slots i');
const presets = document.querySelectorAll('[data-used]');

function showQueue() {
  const n = used.valueAsNumber;
  const capacity = slots.length;
  const invalid = n > capacity;
  slots.forEach((slot, i) => slot.classList.toggle('occupied', i < n));
  document.getElementById('count').textContent = String(n);
  document.getElementById('invalid').classList.toggle('chosen', invalid);
  document.getElementById('valid').classList.toggle('chosen', !invalid);
  for (const button of presets) {
    button.setAttribute('aria-pressed', String(Number(button.dataset.used) === n));
  }
  const value = invalid ? 'None' : `Some(${capacity - n})`;
  document.getElementById('result').value = `free_slots(${capacity}, ${n}) → ${value}`;
}

used.addEventListener('input', showQueue);
for (const button of presets) {
  button.addEventListener('click', () => {
    used.value = button.dataset.used;
    showQueue();
  });
}
showQueue();
document.getElementById('queue').hidden = false;
