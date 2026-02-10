<script>
  import { onMount } from 'svelte';
  import { GetContactInfoList, SaveContactPersonalization, DeleteContactPersonalization } from '../../wailsjs/go/main/App.js';
  
  let contacts = [];
  let loading = false;
  let error = null;
  let editingContact = null;
  let editNotes = '';
  let showNotesModal = false;
  let searchQuery = '';
  
  onMount(async () => {
    await loadContacts();
  });
  
  async function loadContacts() {
    loading = true;
    error = null;
    
    try {
      contacts = await GetContactInfoList();
      console.log('Loaded contacts:', contacts);
    } catch (err) {
      error = err.message || 'Failed to load contacts';
      console.error(err);
    } finally {
      loading = false;
    }
  }
  
  function openNotesModal(contact) {
    editingContact = contact;
    editNotes = contact.notes || '';
    showNotesModal = true;
  }
  
  function closeNotesModal() {
    showNotesModal = false;
    editingContact = null;
    editNotes = '';
  }
  
  async function saveNotes() {
    if (!editingContact) return;
    
    try {
      await SaveContactPersonalization(editingContact.jid, editNotes);
      closeNotesModal();
      await loadContacts();
    } catch (err) {
      alert('Failed to save notes: ' + err.message);
    }
  }
  
  async function deleteNotes(contact) {
    if (!confirm('Delete personalization notes for this contact?')) return;
    
    try {
      await DeleteContactPersonalization(contact.jid);
      await loadContacts();
    } catch (err) {
      alert('Failed to delete notes: ' + err.message);
    }
  }
  
  $: filteredContacts = contacts.filter(c => {
    if (!searchQuery) return true;
    const query = searchQuery.toLowerCase();
    return (
      c.name?.toLowerCase().includes(query) ||
      c.phoneNumber?.toLowerCase().includes(query) ||
      c.pushName?.toLowerCase().includes(query) ||
      c.businessName?.toLowerCase().includes(query)
    );
  });
</script>

<div class="contact-view">
  <div class="header">
    <h2>👥 Contacts</h2>
    <p class="description">Manage WhatsApp contacts and add personalization notes for AI</p>
  </div>

  <div class="search-bar">
    <input 
      type="text" 
      bind:value={searchQuery} 
      placeholder="Search contacts by name or number..."
    />
    <button class="btn-secondary" on:click={loadContacts}>
      🔄 Refresh
    </button>
  </div>

  {#if error}
    <div class="error">{error}</div>
  {/if}

  {#if loading}
    <div class="loading">Loading contacts...</div>
  {:else}
    <div class="contact-list">
      {#each filteredContacts as contact}
        <div class="contact-card">
          <div class="contact-info">
            <div class="contact-name">
              {contact.name || contact.pushName || contact.phoneNumber}
              {#if contact.businessName}
                <span class="business-badge">🏢 {contact.businessName}</span>
              {/if}
            </div>
            <div class="contact-details">
              <span class="phone">{contact.phoneNumber}</span>
              {#if contact.pushName && contact.pushName !== contact.name}
                <span class="push-name">• {contact.pushName}</span>
              {/if}
            </div>
            {#if contact.notes}
              <div class="contact-notes">
                <span class="notes-icon">📝</span>
                <span class="notes-preview">{contact.notes.substring(0, 100)}{contact.notes.length > 100 ? '...' : ''}</span>
              </div>
            {/if}
          </div>
          <div class="contact-actions">
            <button class="btn-small" on:click={() => openNotesModal(contact)}>
              {contact.notes ? 'Edit Notes' : 'Add Notes'}
            </button>
            {#if contact.notes}
              <button class="btn-small btn-danger" on:click={() => deleteNotes(contact)}>
                Delete Notes
              </button>
            {/if}
          </div>
        </div>
      {/each}
      
      {#if filteredContacts.length === 0}
        <div class="empty-state">
          <p>
            {searchQuery ? 'No contacts found matching your search' : 'No contacts yet. Send or receive messages to populate contacts.'}
          </p>
        </div>
      {/if}
    </div>
  {/if}
</div>

{#if showNotesModal}
  <div class="modal-overlay" on:click={closeNotesModal}>
    <div class="modal" on:click|stopPropagation>
      <h3>Personalization Notes</h3>
      <p class="modal-subtitle">
        {editingContact?.name || editingContact?.phoneNumber}
      </p>
      
      <div class="form-group">
        <label>Notes for AI Personalization</label>
        <textarea 
          bind:value={editNotes} 
          rows="10" 
          placeholder="Add notes about this contact for AI personalization...&#10;&#10;Example:&#10;- VIP customer&#10;- Prefers whole wheat products&#10;- Usually orders 5 pcs weekly&#10;- Allergic to nuts"
        ></textarea>
        <p class="help-text">
          These notes will be used by AI to personalize responses for this contact.
        </p>
      </div>
      
      <div class="modal-actions">
        <button class="btn-secondary" on:click={closeNotesModal}>Cancel</button>
        <button class="btn-primary" on:click={saveNotes}>Save Notes</button>
      </div>
    </div>
  </div>
{/if}

<style>
  .contact-view {
    padding: 2rem;
    max-width: 1200px;
    margin: 0 auto;
    height: 100%;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
  }

  .header {
    margin-bottom: 2rem;
  }

  .header h2 {
    margin: 0 0 0.5rem 0;
    color: #e9edef;
  }

  .description {
    color: #8696a0;
    margin: 0;
  }

  .search-bar {
    display: flex;
    gap: 1rem;
    margin-bottom: 2rem;
  }

  .search-bar input {
    flex: 1;
    background: #2a3942;
    border: 1px solid #374955;
    border-radius: 8px;
    padding: 0.75rem;
    color: #e9edef;
    font-size: 1rem;
  }

  .search-bar input:focus {
    outline: none;
    border-color: #25d366;
  }

  .btn-primary, .btn-secondary, .btn-small, .btn-danger {
    padding: 0.75rem 1.5rem;
    border: none;
    border-radius: 8px;
    cursor: pointer;
    font-size: 1rem;
    transition: all 0.2s;
  }

  .btn-primary {
    background: #25d366;
    color: white;
  }

  .btn-primary:hover {
    background: #20bd5a;
  }

  .btn-secondary {
    background: #374955;
    color: #e9edef;
  }

  .btn-small {
    padding: 0.5rem 1rem;
    font-size: 0.875rem;
  }

  .btn-danger {
    background: #dc3545;
    color: white;
  }

  .btn-danger:hover {
    background: #c82333;
  }

  .contact-list {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    flex: 1;
    overflow-y: auto;
    padding-right: 0.5rem;
  }

  .contact-list::-webkit-scrollbar {
    width: 6px;
  }

  .contact-list::-webkit-scrollbar-track {
    background: #0b141a;
  }

  .contact-list::-webkit-scrollbar-thumb {
    background: #374955;
    border-radius: 3px;
  }

  .contact-card {
    background: #202c33;
    border-radius: 8px;
    padding: 1.5rem;
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
  }

  .contact-info {
    flex: 1;
  }

  .contact-name {
    font-size: 1.125rem;
    font-weight: 500;
    color: #e9edef;
    margin-bottom: 0.5rem;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .business-badge {
    font-size: 0.75rem;
    background: #374955;
    padding: 0.25rem 0.5rem;
    border-radius: 4px;
    color: #8696a0;
  }

  .contact-details {
    color: #8696a0;
    font-size: 0.875rem;
    margin-bottom: 0.5rem;
  }

  .phone {
    font-family: monospace;
  }

  .push-name {
    margin-left: 0.5rem;
  }

  .contact-notes {
    background: #2a3942;
    padding: 0.75rem;
    border-radius: 6px;
    margin-top: 0.75rem;
    display: flex;
    gap: 0.5rem;
    align-items: flex-start;
  }

  .notes-icon {
    flex-shrink: 0;
  }

  .notes-preview {
    color: #adbac1;
    font-size: 0.875rem;
    line-height: 1.5;
  }

  .contact-actions {
    display: flex;
    gap: 0.5rem;
    flex-direction: column;
  }

  .empty-state {
    text-align: center;
    padding: 3rem;
    color: #8696a0;
  }

  .error {
    background: #dc3545;
    color: white;
    padding: 1rem;
    border-radius: 8px;
    margin-bottom: 1rem;
  }

  .loading {
    text-align: center;
    padding: 2rem;
    color: #8696a0;
  }

  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.7);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal {
    background: #111b21;
    border-radius: 12px;
    padding: 2rem;
    width: 90%;
    max-width: 600px;
    max-height: 90vh;
    overflow-y: auto;
  }

  .modal h3 {
    margin: 0 0 0.5rem 0;
    color: #e9edef;
  }

  .modal-subtitle {
    color: #8696a0;
    margin: 0 0 1.5rem 0;
  }

  .form-group {
    margin-bottom: 1.5rem;
  }

  .form-group label {
    display: block;
    margin-bottom: 0.5rem;
    color: #e9edef;
    font-weight: 500;
  }

  .form-group textarea {
    width: 100%;
    background: #2a3942;
    border: 1px solid #374955;
    border-radius: 8px;
    padding: 0.75rem;
    color: #e9edef;
    font-size: 1rem;
    font-family: inherit;
    resize: vertical;
  }

  .form-group textarea:focus {
    outline: none;
    border-color: #25d366;
  }

  .help-text {
    margin-top: 0.5rem;
    font-size: 0.875rem;
    color: #8696a0;
  }

  .modal-actions {
    display: flex;
    gap: 1rem;
    justify-content: flex-end;
  }
</style>
