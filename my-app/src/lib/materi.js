// Import isi file HTML sebagai raw string
import kodeKotakAjaib from './kode/kotak-ajaib.html?raw';
import kodeGamePoin from './kode/game-poin.html?raw';
import kodeRobotPenyapa from './kode/robot-penyapa.html?raw';
import htmlMurni from './kode/html-murni.html?raw'
import htmlStyle from './kode/html-style.html?raw'
import htmlCssJs from './kode/html-css-js.html?raw'
import belajarConsole from './kode/belajar-console.html?raw'

export const daftarMateri = [
  {
    slug: "html",
    judul: "Html",
    deskripsi: "HTML (HyperText Markup Language) adalah bahasa markup standar yang digunakan untuk membuat dan menyusun struktur dasar halaman web, di mana elemen-elemennya berupa tag digunakan untuk mengatur berbagai jenis konten seperti teks, gambar, tautan, tabel, dan multimedia agar dapat ditampilkan dengan benar di browser; HTML tidak berfungsi untuk mengatur tampilan secara detail, melainkan fokus pada bagaimana konten diorganisasi dan diberi makna, sehingga biasanya dipadukan dengan CSS untuk desain visual dan JavaScript untuk interaktivitas.",
    kode: htmlMurni
  },
  {
    slug: "html-css",
    judul: "Html dan Css",
    deskripsi: "Hubungan antara HTML dan CSS sangat erat karena keduanya bekerja bersama untuk membangun dan mempercantik halaman web. HTML (HyperText Markup Language) berfungsi sebagai struktur dasar yang menyusun konten seperti teks, gambar, dan tautan, sedangkan CSS (Cascading Style Sheets) digunakan untuk mengatur tampilan dan gaya dari struktur tersebut, seperti warna, font, tata letak, dan responsivitas; dengan kata lain, HTML ibarat kerangka atau “tulang” dari sebuah halaman, sementara CSS adalah “kulit dan pakaian” yang membuatnya terlihat menarik dan nyaman dilihat oleh pengguna.",
    kode: htmlStyle
  },
  {
    slug: "html-css-js",
    judul: "Html, Css dan Javascript",
    deskripsi: "HTML, CSS, dan JavaScript adalah tiga komponen utama dalam pengembangan web yang saling melengkapi, HTML berfungsi sebagai struktur dasar yang menyusun konten halaman, CSS digunakan untuk mengatur tampilan visual seperti warna, tata letak, dan gaya, sedangkan JavaScript berperan menambahkan interaktivitas dan logika sehingga halaman bisa merespons tindakan pengguna. secara sederhana, HTML adalah kerangka, CSS adalah desain atau tampilan, dan JavaScript adalah “otak” yang membuat halaman menjadi dinamis dan hidup.",
    kode: htmlCssJs
  },
  {
    slug: "console",
    judul: "Belajar console output JS",
    deskripsi: "",
    kode: belajarConsole
  },
  {
    slug: "kotak-ajaib",
    judul: "Kotak Ajaib",
    deskripsi: "Belajar event klik dan manipulasi warna kotak.",
    kode: kodeKotakAjaib
  },
  {
    slug: "game-kumpulkan-poin",
    judul: "Game Kumpulkan Poin",
    deskripsi: "Belajar variabel dengan membuat game clicker sederhana.",
    kode: kodeGamePoin
  },
  {
    slug: "robot-penyapa",
    judul: "Robot Penyapa",
    deskripsi: "Belajar mengambil input dengan prompt dan menampilkan pesan.",
    kode: kodeRobotPenyapa
  }
];