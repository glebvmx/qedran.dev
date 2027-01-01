// Illustrate the IP Prefix counter contract without compiling or checking proofs.
const hops = document.getElementById('hops');

function trace() {
  const n = hops.valueAsNumber;
  const expired = n <= 1;
  document.getElementById('count').textContent = n;
  document.getElementById('expired').classList.toggle('chosen', expired);
  document.getElementById('forwarded').classList.toggle('chosen', !expired);
  const value = expired ? 'None' : `Some(${n - 1})`;
  document.getElementById('result').value = `decrement(${n}) → ${value}`;
}

hops.addEventListener('input', trace);
for (const button of document.querySelectorAll('[data-hops]')) {
  button.addEventListener('click', () => {
    hops.value = button.dataset.hops;
    trace();
  });
}
trace();
document.getElementById('trace').hidden = false;
