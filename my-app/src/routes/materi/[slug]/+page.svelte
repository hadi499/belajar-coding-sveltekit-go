<script>
  // Tangkap data spesifik dari +page.js
  let { data } = $props();

  // Karena data ini reaktif dari server, kita bisa simpan di variabel biasa
  let materiAktif = data.materiAktif;

  // Script pembajak console dengan tampilan ala Chrome DevTools
  let scriptConsole = `
    <script>
      const consoleAsli = console.log;
      let antreanLog = []; 
      
      console.log = function(...pesan) {
        consoleAsli(...pesan);
        const teks = pesan.join(' ');
        
        if (!document.body) {
          antreanLog.push(teks);
          return;
        }
        tulisKeLayar(teks);
      };

      function tulisKeLayar(teks) {
        let kotakConsole = document.getElementById('layar-console');
        let wadahLog = document.getElementById('wadah-log');
        
        if (!kotakConsole) {
          kotakConsole = document.createElement('div');
          kotakConsole.id = 'layar-console';
          kotakConsole.style.cssText = 'background-color: #ffffff; border-top: 1px solid #ccc; font-family: "Consolas", "Menlo", "Monaco", monospace; font-size: 13px; text-align: left; margin-top: 30px; box-shadow: 0 -2px 10px rgba(0,0,0,0.05);';
          
          const header = document.createElement('div');
          header.style.cssText = 'background-color: #f1f3f4; padding: 5px 15px; border-bottom: 1px solid #ccc; color: #5f6368; font-family: sans-serif; font-size: 12px; font-weight: bold; display: flex; align-items: center; gap: 5px;';
          header.innerHTML = '<span style="color: #1a73e8;">Console</span>';
          
          wadahLog = document.createElement('div');
          wadahLog.id = 'wadah-log';
          wadahLog.style.cssText = 'padding: 0; min-height: 100px; max-height: 300px; overflow-y: auto;';
          
          kotakConsole.appendChild(header);
          kotakConsole.appendChild(wadahLog);
          document.body.appendChild(kotakConsole);
        }
        
        const barisLog = document.createElement('div');
        barisLog.style.cssText = 'padding: 4px 15px 4px 5px; border-bottom: 1px solid #f0f0f0; display: flex; gap: 10px; color: #303942;';
        
        const ikonPanah = document.createElement('span');
        ikonPanah.style.cssText = 'color: #b0bec5; font-size: 10px; padding-top: 2px; user-select: none;';
        ikonPanah.innerHTML = '▶'; 
        
        const isiPesan = document.createElement('span');
        isiPesan.innerText = teks;
        
        barisLog.appendChild(ikonPanah);
        barisLog.appendChild(isiPesan);
        wadahLog.appendChild(barisLog);
        wadahLog.scrollTop = wadahLog.scrollHeight;
      }

      window.addEventListener('DOMContentLoaded', () => {
        antreanLog.forEach(teks => tulisKeLayar(teks));
      });
    <\/script>
  `;

  // Gabungkan script console dengan kode HTML yang ditarik dari database PostgreSQL
  // Kita menggunakan variabel JSON dari backend (kode_html)
  let kodeAkhir = $derived(
    materiAktif ? scriptConsole + materiAktif.kode_html : "",
  );
</script>

<svelte:window
  onkeydown={(e) => {
    if (e.ctrlKey || e.metaKey) {
      if (
        e.key === "c" ||
        e.key === "C" ||
        e.key === "x" ||
        e.key === "X" ||
        e.key === "a" ||
        e.key === "A"
      ) {
        e.preventDefault();
      }
    }
  }}
/>

<main class="detail-container">
  <header class="detail-header">
    <h1>{materiAktif.judul}</h1>
    <p>{materiAktif.deskripsi}</p>
  </header>

  <div class="vertical-view">
    <div class="pane code-pane">
      <div class="pane-header">📝 Source Code (HTML/CSS/JS)</div>
      <div
        class="code-container"
        role="presentation"
        oncopy={(e) => e.preventDefault()}
        oncontextmenu={(e) => e.preventDefault()}
        onselectstart={(e) => e.preventDefault()}
      >
        <pre><code>{materiAktif.kode_html}</code></pre>
      </div>
    </div>

    <div class="pane output-pane">
      <div class="pane-header">✨ Live Output</div>
      <div class="output-container">
        <iframe
          srcdoc={kodeAkhir}
          title="Live Output"
          sandbox="allow-scripts allow-modals allow-popups allow-popups-to-escape-sandbox"
        >
        </iframe>
      </div>
    </div>
  </div>
</main>

<style>
  /* Masukkan CSS Detail page Anda yang sebelumnya di sini */
  :global(body) {
    background-color: #f4faff;
    margin: 0;
  }
  .detail-container {
    max-width: 1400px;
    margin: 0 auto;
    padding: 30px;
    font-family: sans-serif;
  }
  .detail-header {
    margin-bottom: 30px;
    text-align: center;
  }
  .detail-header h1 {
    font-size: 2.5em;
    color: #0056b3;
    margin-bottom: 10px;
  }
  .detail-header p {
    font-size: 1.2em;
    color: #444;
  }
  .btn-back {
    display: inline-block;
    margin-bottom: 20px;
    text-decoration: none;
    color: #fff;
    background: #4dabf7;
    padding: 10px 20px;
    border-radius: 8px;
    font-weight: bold;
  }
  .vertical-view {
    display: flex;
    flex-direction: column;
    gap: 40px;
  }
  .pane {
    display: flex;
    flex-direction: column;
    border: 2px solid #a5d8ff;
    border-radius: 12px;
    overflow: hidden;
    background: #fff;
    box-shadow: 0 8px 16px rgba(0, 123, 255, 0.1);
  }
  .code-pane {
    min-height: 500px;
  }
  .output-pane {
    height: 70vh;
    min-height: 500px;
  }
  .pane-header {
    background: #e7f5ff;
    color: #0056b3;
    padding: 15px 20px;
    font-weight: bold;
    font-size: 18px;
    border-bottom: 2px solid #a5d8ff;
  }
  .code-container {
    flex: 1;
    background: #1e1e1e;
    overflow: auto;
    padding: 20px;
  }
  .code-container code {
    color: #d4d4d4;
    font-family: "Consolas", monospace;
    font-size: 22px;
    line-height: 1.5;
    white-space: pre;
    user-select: none;
    -webkit-user-select: none;
  }
  .code-container pre {
    margin: 0;
    white-space: pre;
  }
  .output-container {
    flex: 1;
    display: flex;
    background: white;
  }
  .output-container iframe {
    flex: 1;
    width: 100%;
    border: none;
    display: block;
  }
</style>
