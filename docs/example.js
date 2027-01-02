// The browser models the hop counter only. The linked AnTT proofs run separately.
const hops = document.getElementById('hops');
const presets = document.querySelectorAll('[data-hops]');

function trace() {
  const n = hops.valueAsNumber;
  const expired = n <= 1;
  document.getElementById('count').textContent = String(n);
  document.getElementById('incoming').textContent = String(n);
  document.getElementById('decision').textContent = expired ? 'Drop' : 'Forward';
  document.getElementById('arrow').textContent = expired ? '×' : '→';
  document.getElementById('outgoing').textContent = expired ? '—' : String(n - 1);
  document.getElementById('expired').classList.toggle('chosen', expired);
  document.getElementById('forwarded').classList.toggle('chosen', !expired);
  for (const button of presets) {
    button.setAttribute('aria-pressed', String(Number(button.dataset.hops) === n));
  }
  const value = expired ? 'None' : `Some(${n - 1})`;
  document.getElementById('result').value = `decrement(${n}) → ${value}`;
}

hops.addEventListener('input', trace);
for (const button of presets) {
  button.addEventListener('click', () => {
    hops.value = button.dataset.hops;
    trace();
  });
}
trace();
document.getElementById('trace').hidden = false;
document.getElementById('route').hidden = false;
