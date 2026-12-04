// Fills the district list when the province changes, without reloading the page.
// Without this script the "Show districts" button reloads the page with ?province=.
(() => {
  const picker = document.getElementById('province-picker');
  const district = document.getElementById('district');
  const hidden = document.getElementById('province-hidden');
  if (!picker || !district || !hidden) return;

  picker.querySelector('button').hidden = true;
  picker.querySelector('select').addEventListener('change', async (event) => {
    const plate = event.target.value;
    hidden.value = plate;
    district.replaceChildren(new Option('Select a district', ''));
    if (!plate) return;

    const res = await fetch('/address/districts?province=' + encodeURIComponent(plate));
    if (!res.ok) return;
    const body = await res.json();
    for (const d of body.districts) district.add(new Option(d.name, d.name));
  });
})();
