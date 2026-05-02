<script>
  import { goto } from "$app/navigation";

  let username = $state("");
  let password = $state("");
  let statusPesan = $state("");
  let isError = $state(false);

  async function prosesRegister() {
    statusPesan = "Memproses... ⏳";
    isError = false;

    try {
      // Sesuaikan URL dengan route di main.go Anda (misal: /api/register)
      const respon = await fetch("http://localhost:8080/register", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          username: username,
          password: password,
        }),
      });

      const data = await respon.json();

      if (respon.ok) {
        statusPesan = "Registrasi berhasil! Mengalihkan ke halaman Login... ✅";
        setTimeout(() => {
          goto("/login");
        }, 1500);
      } else {
        isError = true;
        statusPesan = data.error || "Gagal registrasi";
      }
    } catch (err) {
      isError = true;
      statusPesan = "Terjadi kesalahan jaringan ❌";
      console.error(err);
    }
  }
</script>

<main class="auth-container">
  <h2>Buat Akun Admin 📝</h2>

  <form
    onsubmit={(e) => {
      e.preventDefault();
      prosesRegister();
    }}
  >
    <div class="form-group">
      <label>Username</label>
      <input
        type="text"
        bind:value={username}
        required
        placeholder="Masukkan username"
      />
    </div>

    <div class="form-group">
      <label>Password</label>
      <input
        type="password"
        bind:value={password}
        required
        placeholder="Masukkan password"
      />
    </div>

    <button type="submit" class="btn-auth">Register</button>
  </form>

  {#if statusPesan}
    <p class="status-msg" style="color: {isError ? '#e74c3c' : '#2ecc71'};">
      {statusPesan}
    </p>
  {/if}

  <p class="link-bawah">
    Sudah punya akun? <a href="/login">Login di sini</a>
  </p>
</main>

<style>
  .auth-container {
    max-width: 400px;
    margin: 60px auto;
    padding: 30px;
    background: #fff;
    border-radius: 12px;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
    font-family: sans-serif;
    text-align: center;
  }
  h2 {
    color: #2c3e50;
    margin-bottom: 25px;
  }
  .form-group {
    margin-bottom: 20px;
    text-align: left;
  }
  label {
    display: block;
    font-weight: bold;
    color: #34495e;
    margin-bottom: 8px;
  }
  input {
    width: 100%;
    padding: 12px;
    border: 1px solid #ccc;
    border-radius: 6px;
    box-sizing: border-box;
    font-size: 16px;
  }
  input:focus {
    border-color: #3498db;
    outline: none;
  }
  .btn-auth {
    width: 100%;
    padding: 14px;
    background-color: #3498db;
    color: white;
    border: none;
    border-radius: 6px;
    font-size: 16px;
    font-weight: bold;
    cursor: pointer;
    transition: 0.2s;
  }
  .btn-auth:hover {
    background-color: #2980b9;
  }
  .status-msg {
    margin-top: 15px;
    font-weight: bold;
  }
  .link-bawah {
    margin-top: 20px;
    font-size: 14px;
    color: #7f8c8d;
  }
  .link-bawah a {
    color: #3498db;
    text-decoration: none;
    font-weight: bold;
  }
</style>
