<script>
  import { SendMessage, GetContacts } from '../../wailsjs/go/main/App.js';
  
  let phone = '';
  let message = '';
  let contacts = [];
  let loading = false;
  let result = null;
  let showContacts = false;
  let searchQuery = '';
  
  $: filteredContacts = contacts.filter(c => 
    c.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
    c.phone.includes(searchQuery)
  );
  
  async function loadContacts() {
    loading = true;
    contacts = await GetContacts();
    showContacts = true;
    loading = false;
  }
  
  async function handleSend() {
    if (!phone || !message) return;
    
    loading = true;
    result = null;
    result = await SendMessage(phone, message);
    loading = false;
    
    if (result.success) {
      phone = '';
      message = '';
      setTimeout(() => result = null, 3000);
    }
  }
  
  function selectContact(contact) {
    phone = contact.phone;
    showContacts = false;
    searchQuery = '';
  }
</script>

<div class="send-container">
  <h2>Kirim Pesan</h2>
  
  <div class="form">
    <div class="form-group">
      <label>Nomor Telepon</label>
      <div class="input-with-button">
        <input type="text" bind:value={phone} placeholder="628123456789" />
        <button class="load-btn" on:click={loadContacts} disabled={loading}>
          {loading ? '...' : '📋 Kontak'}
        </button>
      </div>
    </div>
    
    {#if showContacts}
      <div class="contacts-section">
        <div class="contacts-header">
          <input 
            type="text" 
            class="search-input"
            bind:value={searchQuery} 
            placeholder="🔍 Cari nama atau nomor..."
          />
          <button class="close-btn" on:click={() => showContacts = false}>✕</button>
        </div>
        
        {#if filteredContacts.length > 0}
          <div class="contacts-grid">
            {#each filteredContacts.slice(0, 20) as contact}
              <div class="contact-card" on:click={() => selectContact(contact)}>
                <div class="contact-avatar">{contact.name[0]?.toUpperCase() || '?'}</div>
                <div class="contact-details">
                  <div class="contact-name">{contact.name}</div>
                  <div class="contact-phone">{contact.phone}</div>
                </div>
              </div>
            {/each}
          </div>
        {:else}
          <div class="empty-state">
            <p>Tidak ada kontak ditemukan</p>
          </div>
        {/if}
      </div>
    {/if}
    
    <div class="form-group">
      <label>Pesan</label>
      <textarea bind:value={message} placeholder="Tulis pesan..." rows="6"></textarea>
    </div>
    
    <button class="send-btn" on:click={handleSend} disabled={loading || !phone || !message}>
      {loading ? 'Mengirim...' : '✉️ Kirim Pesan'}
    </button>
    
    {#if result}
      <div class="result {result.success ? 'success' : 'error'}">
        {result.success ? '✓ Pesan terkirim!' : '✗ ' + result.error}
      </div>
    {/if}
  </div>
</div>

<style>
  .send-container {
    height: 100%;
    overflow-y: auto;
    padding: 2rem;
    max-width: 800px;
    margin: 0 auto;
  }

  h2 {
    margin: 0 0 1.5rem 0;
    color: #e9edef;
  }

  .form {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  label {
    color: #8696a0;
    font-size: 0.9rem;
    font-weight: 500;
  }

  .input-with-button {
    display: flex;
    gap: 0.5rem;
  }

  input, textarea {
    background: #2a3942;
    border: 1px solid #374955;
    border-radius: 8px;
    padding: 0.75rem;
    color: #e9edef;
    font-size: 1rem;
    font-family: inherit;
  }

  input {
    flex: 1;
  }

  textarea {
    resize: vertical;
    min-height: 100px;
  }

  input:focus, textarea:focus {
    outline: none;
    border-color: #25d366;
  }

  .load-btn {
    background: #2a3942;
    color: #e9edef;
    border: 1px solid #374955;
    padding: 0.75rem 1rem;
    border-radius: 8px;
    cursor: pointer;
    font-size: 0.9rem;
    white-space: nowrap;
    transition: all 0.2s;
  }

  .load-btn:hover:not(:disabled) {
    background: #374955;
  }

  .load-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .contacts-section {
    background: #202c33;
    border-radius: 12px;
    padding: 1rem;
    max-height: 500px;
    overflow: hidden;
    display: flex;
    flex-direction: column;
  }

  .contacts-header {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 1rem;
  }

  .search-input {
    flex: 1;
    background: #2a3942;
    border: 1px solid #374955;
    border-radius: 8px;
    padding: 0.75rem;
    color: #e9edef;
    font-size: 0.9rem;
  }

  .close-btn {
    background: #2a3942;
    color: #8696a0;
    border: 1px solid #374955;
    padding: 0.75rem 1rem;
    border-radius: 8px;
    cursor: pointer;
    font-size: 1.2rem;
    line-height: 1;
    transition: all 0.2s;
  }

  .close-btn:hover {
    background: #ff4444;
    color: white;
    border-color: #ff4444;
  }

  .contacts-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
    gap: 0.75rem;
    overflow-y: auto;
    max-height: 400px;
    padding-right: 0.5rem;
  }

  .contacts-grid::-webkit-scrollbar {
    width: 6px;
  }

  .contacts-grid::-webkit-scrollbar-track {
    background: #111b21;
    border-radius: 3px;
  }

  .contacts-grid::-webkit-scrollbar-thumb {
    background: #374955;
    border-radius: 3px;
  }

  .contacts-grid::-webkit-scrollbar-thumb:hover {
    background: #8696a0;
  }

  .contact-card {
    background: #2a3942;
    padding: 1rem;
    border-radius: 12px;
    cursor: pointer;
    transition: all 0.2s;
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 0.75rem;
  }

  .contact-card:hover {
    background: #374955;
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(37, 211, 102, 0.2);
  }

  .contact-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    background: linear-gradient(135deg, #25d366, #20bd5a);
    color: #111b21;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    font-size: 1.25rem;
  }

  .contact-details {
    width: 100%;
  }

  .contact-name {
    color: #e9edef;
    font-weight: 600;
    font-size: 0.9rem;
    margin-bottom: 0.25rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .contact-phone {
    color: #8696a0;
    font-size: 0.8rem;
  }

  .empty-state {
    text-align: center;
    padding: 2rem;
    color: #8696a0;
  }

  .send-btn {
    background: #25d366;
    color: #111b21;
    border: none;
    padding: 1rem;
    border-radius: 8px;
    font-size: 1rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
  }

  .send-btn:hover:not(:disabled) {
    background: #20bd5a;
    transform: translateY(-1px);
  }

  .send-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .result {
    padding: 1rem;
    border-radius: 8px;
    text-align: center;
    font-weight: 500;
  }

  .result.success {
    background: #25d366;
    color: #111b21;
  }

  .result.error {
    background: #ff4444;
    color: white;
  }
</style>
