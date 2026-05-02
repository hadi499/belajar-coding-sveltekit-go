<script>
  import { goto } from "$app/navigation";

  let username = $state("");
  let password = $state("");
  let statusPesan = $state("");

  async function prosesLogin() {
    statusPesan = "Memeriksa kredensial... ⏳";

    try {
      // Sesuaikan URL dengan route di main.go Anda
      const respon = await fetch("http://localhost:8080/api/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          username: username,
          password: password,
        }),
      });

      const data = await respon.json();

      if (respon.ok) {
        // ⬇️ INI BAGIAN PENTING: Simpan token ke browser
        localStorage.setItem("jwt_token", data.token);
        localStorage.setItem("username", username);

        statusPesan = "Login berhasil! ✅";

        // Arahkan ke halaman utama (Home)
        setTimeout(() => {
          window.location.href = "/admin/dashboard"; // Pakai window.location agar layout ke-refresh
        }, 500);
      } else {
        statusPesan = data.error || "Username atau password salah ❌";
      }
    } catch (err) {
      statusPesan = "Terjadi kesalahan jaringan ❌";
      console.error(err);
    }
  }
</script>

<main class="auth-container">
  <h2>Login Admin 🔐</h2>

  <form
    onsubmit={(e) => {
      e.preventDefault();
      prosesLogin();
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

    <button type="submit" class="btn-auth">Login</button>
  </form>

  {#if statusPesan}
    <p class="status-msg">{statusPesan}</p>
  {/if}

  <p class="link-bawah">
    Belum punya akun? <a href="/register">Register di sini</a>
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
