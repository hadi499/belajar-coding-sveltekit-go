<script>
  // 1. Tulis kode materi Anda di sini (atau ambil dari database)
  let kodeAsli = ``;

  // 2. Buang spasi kosong berlebih di awal & akhir agar rapi saat masuk textarea
  let kodePythonBersih = kodeAsli.replace(/^[ \t]+/gm, "").trim();

  // 3. Template Interaktif (Ada Editor, Tombol Run, dan Layar Output)
  let templatePython = `
<!DOCTYPE html>
<html>
<head>
  <script src="https://cdnjs.cloudflare.com/ajax/libs/brython/3.12.0/brython.min.js"><\/script>
  <script src="https://cdnjs.cloudflare.com/ajax/libs/brython/3.12.0/brython_stdlib.js"><\/script>
  
  <style>
    body { 
      margin: 0; font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; 
      display: flex; flex-direction: column; height: 100vh; background-color: #e7e9eb;
    }
    
    /* Header ala W3Schools */
    .header { 
      background: #f1f1f1; padding: 10px 20px; display: flex; 
      justify-content: space-between; align-items: center; border-bottom: 1px solid #ccc;
    }
    .header h3 { margin: 0; color: #333; font-size: 16px; }
    
    /* Tombol Run Hijau W3Schools */
    .btn-run { 
      background: #04AA6D; color: white; border: none; padding: 8px 25px; 
      border-radius: 4px; cursor: pointer; font-size: 15px; font-weight: bold;
      transition: background 0.2s;
    }
    .btn-run:hover { background: #059862; }

    /* Layout Panel Kiri (Editor) dan Kanan (Output) */
    .container { display: flex; flex: 1; flex-direction: column; padding: 10px; gap: 10px; }
    @media (min-width: 600px) { .container { flex-direction: row; } }
    
    .panel { 
      flex: 1; display: flex; flex-direction: column; 
      background: white; border: 1px solid #ccc; border-radius: 4px; overflow: hidden;
    }
    .panel-title { background: #f1f1f1; padding: 5px 10px; font-size: 12px; color: #555; border-bottom: 1px solid #eee; }
    
    /* Text Area untuk murid mengetik */
    #code-editor { 
      flex: 1; border: none; resize: none; outline: none; padding: 15px; 
      font-family: Consolas, "courier new", monospace; font-size: 15px; 
      background: #ffffff; color: #000;
    }
    
    /* Layar Output */
    #output-layar { 
      flex: 1; margin: 0; padding: 15px; font-family: Consolas, "courier new", monospace; 
      font-size: 15px; color: #000; white-space: pre-wrap; word-wrap: break-word; 
      background: #ffffff; overflow-y: auto;
    }
    .teks-error { color: #d9534f; }
  </style>
</head>

<!-- Panggil Brython saat halaman dimuat -->
<body onload="brython()">
  
  <div class="header">
    <h3>Uji Coba Python</h3>
    <button id="btn-run" class="btn-run">Run ❯</button>
  </div>

  <div class="container">
    <!-- Panel Kiri: Tempat Murid Mengetik Code -->
    <div class="panel">
      <div class="panel-title">Source Code:</div>
      <textarea id="code-editor" spellcheck="false">${kodePythonBersih}</textarea>
    </div>
    
    <!-- Panel Kanan: Tempat Hasil Print Muncul -->
    <div class="panel">
      <div class="panel-title">Output:</div>
      <pre id="output-layar"></pre>
    </div>
  </div>

  <script>
    // Fungsi bantuan JS untuk menggambar teks ke output
    window.cetakKeTerminal = function(teks, isError = false) {
      const layar = document.getElementById('output-layar');
      const span = document.createElement('span');
      if (isError) span.className = 'teks-error';
      span.innerText = teks;
      layar.appendChild(span);
    };
  <\/script>

  <!-- Skrip Utama Penggerak Tombol Run -->
  <script type="text/python">
import sys
import traceback
from browser import document, window

# Membajak sistem print() agar masuk ke panel kanan
class OutputStandar:
    def write(self, teks): window.cetakKeTerminal(teks, False)
    def flush(self): pass

class OutputError:
    def write(self, teks): window.cetakKeTerminal(teks, True)
    def flush(self): pass

sys.stdout = OutputStandar()
sys.stderr = OutputError()

# Fungsi yang akan dipanggil saat tombol Run diklik
def jalankan_kode(ev=None):
    # 1. Bersihkan layar output sebelumnya
    document["output-layar"].innerHTML = ""
    
    # 2. Ambil teks yang diketik murid dari Textarea
    kode = document["code-editor"].value
    
    # 3. Eksekusi kodenya!
    try:
        # Menggunakan namespace {} agar setiap kali 'Run' ditekan, ia mulai dari kondisi bersih
        exec(kode, {})
    except Exception as e:
        traceback.print_exc()

# Hubungkan tombol HTML dengan fungsi Python di atas
document["btn-run"].bind("click", jalankan_kode)

# Otomatis klik 'Run' satu kali saat halaman pertama kali dibuka
jalankan_kode()
  <\/script>
</body>
</html>
  `;
</script>

<!-- Tampilan Iframe (Lebarkan tingginya agar lebih nyaman) -->
<iframe
  srcdoc={templatePython}
  title="Python Editor"
  sandbox="allow-scripts"
  style="width: 100%; height: 500px; border: 1px solid #ccc; border-radius: 8px; box-shadow: 0 4px 10px rgba(0,0,0,0.1);"
>
</iframe>
