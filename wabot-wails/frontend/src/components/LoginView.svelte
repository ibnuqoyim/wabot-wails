<script>
  import { createEventDispatcher, onDestroy } from 'svelte';
  import { Login } from '../../wailsjs/go/main/App.js';

  export let connectionStatus;

  const dispatch = createEventDispatcher();

  let loading = false;
  let qrCode = '';
  let error = '';
  let qrExpired = false;
  let qrTimer;

  onDestroy(() => {
    if (qrTimer) clearTimeout(qrTimer);
  });

  async function handleConnect() {
    loading = true;
    error = '';
    qrCode = '';
    qrExpired = false;

    try {
      const result = await Login();
      
      if (!result.success) {
        error = result.error || 'Failed to connect';
        loading = false;
        return;
      }

      if (result.connected) {
        // Already connected (existing session)
        dispatch('login', { qrCode: '' });
      } else if (result.qrCode) {
        // New QR code received
        qrCode = result.qrCode;
        startQRTimer();
        dispatch('login', { qrCode: result.qrCode });
      }
      
      loading = false;
    } catch (err) {
      error = 'Failed to connect: ' + err.message;
      loading = false;
    }
  }

  function startQRTimer() {
    if (qrTimer) clearTimeout(qrTimer);
    qrExpired = false;
    
    // QR code expires after 30 seconds
    qrTimer = setTimeout(() => {
      qrExpired = true;
    }, 30000);
  }

  async function handleRegenerate() {
    await handleConnect();
  }
</script>

<div class="login-container">
  <div class="login-card">
    <div class="logo">
      <svg viewBox="0 0 48 48" width="80" height="80">
        <path fill="#25D366" d="M24 0C10.745 0 0 10.745 0 24c0 4.243 1.099 8.224 3.021 11.675L0 48l12.685-3.321C16.065 46.573 19.904 48 24 48c13.255 0 24-10.745 24-24S37.255 0 24 0zm11.13 33.801c-.458 1.293-2.703 2.508-3.717 2.639-1.014.131-1.014.916-6.437-1.358-5.423-2.274-8.847-7.828-9.119-8.189-.272-.361-2.223-2.989-2.223-5.703 0-2.714 1.403-4.045 1.903-4.591.5-.546 1.089-.682 1.451-.682.362 0 .724.006 1.041.019.334.013.783-.127 1.224 1.003.458 1.175 1.562 3.889 1.699 4.174.137.285.228.617.046.978-.182.361-.272.587-.544.904-.272.317-.572.708-.817.95-.272.272-.556.566-.239 1.112.317.546 1.408 2.355 3.023 3.814 2.077 1.876 3.828 2.459 4.372 2.736.544.277.862.231 1.179-.139.317-.37 1.358-1.607 1.72-2.161.362-.554.724-.462 1.224-.277.5.185 3.178 1.521 3.722 1.798.544.277.906.415 1.041.646.135.231.135 1.338-.323 2.631z"/>
      </svg>
    </div>

    <h2>WhatsApp Bot</h2>
    <p class="subtitle">Scan QR code untuk menghubungkan akun WhatsApp Anda</p>

    {#if error}
      <div class="error-message">
        ⚠️ {error}
      </div>
    {/if}

    {#if qrCode}
      <div class="qr-container">
        <div class="qr-wrapper" class:expired={qrExpired}>
          <img src={qrCode} alt="QR Code" class="qr-code" />
          {#if qrExpired}
            <div class="qr-overlay">
              <div class="expired-message">
                <svg viewBox="0 0 24 24" width="48" height="48" fill="currentColor">
                  <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm1 15h-2v-2h2v2zm0-4h-2V7h2v6z"/>
                </svg>
                <p>QR Code Expired</p>
                <button class="regenerate-btn" on:click={handleRegenerate} disabled={loading}>
                  {loading ? 'Generating...' : '🔄 Regenerate QR'}
                </button>
              </div>
            </div>
          {/if}
        </div>
        
        <p class="qr-instruction">
          1. Buka WhatsApp di HP Anda<br/>
          2. Tap Menu atau Settings → Linked Devices<br/>
          3. Tap "Link a Device"<br/>
          4. Scan QR code ini
        </p>
        
        {#if !qrExpired}
          <button class="reload-btn" on:click={handleRegenerate} disabled={loading}>
            🔄 Reload QR
          </button>
        {/if}
      </div>
    {:else if !loading}
      <button class="connect-btn" on:click={handleConnect}>
        <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor">
          <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-2 15l-5-5 1.41-1.41L10 14.17l7.59-7.59L19 8l-9 9z"/>
        </svg>
        Connect WhatsApp
      </button>
    {:else}
      <div class="loading">
        <div class="spinner"></div>
        <p>Generating QR Code...</p>
      </div>
    {/if}
  </div>
</div>

<style>
  .login-container {
    display: flex;
    justify-content: center;
    align-items: center;
    height: 100%;
    padding: 2rem;
    background: linear-gradient(135deg, #111b21 0%, #1a2730 100%);
  }

  .login-card {
    background: #202c33;
    border-radius: 16px;
    padding: 3rem;
    max-width: 500px;
    width: 100%;
    text-align: center;
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.4);
  }

  .logo {
    margin-bottom: 1.5rem;
  }

  h2 {
    margin: 0 0 0.5rem 0;
    font-size: 2rem;
    color: #e9edef;
  }

  .subtitle {
    color: #8696a0;
    margin: 0 0 2rem 0;
    font-size: 0.95rem;
  }

  .error-message {
    background: #ff4444;
    color: white;
    padding: 1rem;
    border-radius: 8px;
    margin-bottom: 1.5rem;
    font-size: 0.9rem;
  }

  .qr-container {
    margin-top: 2rem;
  }

  .qr-wrapper {
    position: relative;
    display: inline-block;
  }

  .qr-wrapper.expired .qr-code {
    opacity: 0.3;
    filter: blur(2px);
  }

  .qr-code {
    width: 256px;
    height: 256px;
    margin: 0 auto 1.5rem;
    border-radius: 12px;
    background: white;
    padding: 1rem;
    transition: all 0.3s;
  }

  .qr-overlay {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgba(17, 27, 33, 0.9);
    border-radius: 12px;
    margin-bottom: 1.5rem;
  }

  .expired-message {
    text-align: center;
    color: #e9edef;
  }

  .expired-message svg {
    color: #ffa500;
    margin-bottom: 0.5rem;
  }

  .expired-message p {
    margin: 0.5rem 0 1rem 0;
    font-weight: 600;
  }

  .qr-instruction {
    color: #8696a0;
    font-size: 0.875rem;
    line-height: 1.6;
    text-align: left;
    background: #111b21;
    padding: 1rem;
    border-radius: 8px;
    margin-bottom: 1rem;
  }

  .connect-btn, .regenerate-btn, .reload-btn {
    background: #25d366;
    color: #111b21;
    border: none;
    padding: 1rem 2rem;
    border-radius: 8px;
    font-size: 1rem;
    font-weight: 600;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    transition: all 0.2s;
  }

  .reload-btn {
    background: #2a3942;
    color: #e9edef;
    padding: 0.75rem 1.5rem;
    font-size: 0.9rem;
  }

  .connect-btn:hover, .regenerate-btn:hover {
    background: #20bd5a;
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(37, 211, 102, 0.3);
  }

  .reload-btn:hover {
    background: #374955;
    transform: translateY(-2px);
  }

  .connect-btn:active, .regenerate-btn:active, .reload-btn:active {
    transform: translateY(0);
  }

  .connect-btn:disabled, .regenerate-btn:disabled, .reload-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
    transform: none;
  }

  .loading {
    padding: 2rem;
  }

  .spinner {
    width: 48px;
    height: 48px;
    border: 4px solid #2a3942;
    border-top-color: #25d366;
    border-radius: 50%;
    margin: 0 auto 1rem;
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  .loading p {
    color: #8696a0;
    margin: 0;
  }
</style>
