// Jalankan dari folder frontend:  node scripts/restyle.mjs
import fs from 'node:fs';
const files = [
  'src/views/QueueManagementView.vue', 'src/views/MasterDataView.vue', 'src/views/SettingsView.vue',
  'src/components/admin/DataCard.vue', 'src/components/admin/QueueTable.vue', 'src/components/admin/StatCard.vue',
];
const map = [
  // biru utama (ganti ungu / indigo)
  [/#6554ed/gi, '#4680ff'], [/#465fff/gi, '#4680ff'], [/#8a7cf2/gi, '#4680ff'], [/#2563eb/gi, '#4680ff'],
  [/#5142db/gi, '#3a6fe0'], [/#3641d9/gi, '#3a6fe0'],
  [/#f0edff|#eeedff|#edf2ff|#e8f1ff/gi, '#e8f0ff'], [/#e7e2ff|#dfe7ff/gi, '#d6e4ff'],
  [/#fbfaff|#fbfcff/gi, '#f5f8ff'], [/#f8f8fc|#f9fafb/gi, '#f7f9fb'],
  [/rgba\(101,84,237,\.16\)/g, 'rgba(70,128,255,.28)'],
  // hijau
  [/#078764|#039855|#12b76a|#16794c/gi, '#16a05a'], [/#e6f7f0|#eaf6f1|#ecfdf3|#eaf7f1/gi, '#e6f9ef'], [/#15966f|#16a36a/gi, '#2ed06f'],
  [/#a65d00/gi, '#b45309'],
  // teks & border netral
  [/#25263b|#292a40|#303744|#34354c|#101828|#172033/gi, '#202b3c'],
  [/#e3e5ef|#ececf3|#e7e8f0|#e3e4ee|#e5eaf0|#e1e7ee/gi, '#eef1f5'],
  // sudut: card/tombol tidak terlalu bulat (gaya Admindek)
  [/rounded-(2xl|xl|lg|md|\[18px\]|\[10px\])(?![\w-])/g, 'rounded'],
];
for (const f of files) {
  if (!fs.existsSync(f)) { console.log('lewati (tidak ada):', f); continue; }
  fs.copyFileSync(f, f + '.bak');
  let s = fs.readFileSync(f, 'utf8');
  for (const [re, to] of map) s = s.replace(re, to);
  fs.writeFileSync(f, s);
  console.log('diubah:', f);
}