Panduan File Maskot Animasi DompetMungil
========================================

Letakkan file animasi maskot Anda di folder ini (/public/assets/mascots/)
dengan konvensi nama berikut:

- usagi.gif  (atau usagi.mp4 / usagi.webm)  -> Usagi Kelinci
- yuzu.gif   (atau yuzu.mp4 / yuzu.webm)    -> Yuzu Capybara
- mochi.gif  (atau mochi.mp4 / mochi.webm)  -> Mochi Kucing
- kibo.gif   (atau kibo.mp4 / kibo.webm)    -> Kibo Shiba
- bambu.gif  (atau bambu.mp4 / bambu.webm)  -> Bambu Panda

Setelah menyalin file, aktifkan di manifest.json pada folder ini agar aplikasi
memuat animasi tanpa error 404 di console browser. Contoh:

{
  "usagi": "usagi.gif",
  "yuzu": "yuzu.mp4",
  "mochi": "mochi.gif",
  "kibo": null,
  "bambu": "bambu.webm"
}

Nilai null otomatis memakai avatar SVG bawaan dengan animasi bob halus
(dan menghormati pengaturan prefers-reduced-motion perangkat).
