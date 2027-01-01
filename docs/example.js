// An illustration of the branch in lib.rt. No compilation or proof checking.
const byId = id => document.getElementById(id);
const x = byId('x');
const y = byId('y');

function trace() {
  const a = x.valueAsNumber;
  const b = y.valueAsNumber;
  byId('xv').textContent = a;
  byId('yv').textContent = b;
  byId('right').classList.toggle('chosen', a < b);
  byId('left').classList.toggle('chosen', a >= b);
  byId('result').value = `max(${a}, ${b}) → ${a < b ? b : a}`;
}

byId('trace').addEventListener('input', trace);
trace();
byId('trace').hidden = false;
