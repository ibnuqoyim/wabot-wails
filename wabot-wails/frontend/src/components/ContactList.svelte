<script>
  export let contacts = [];
  export let selectedContact = null;
  export let onSelectContact;
  
  let searchQuery = '';
  
  $: filteredContacts = contacts.filter(c =>
    c.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
    c.phone.includes(searchQuery)
  );
  
  function handleSelect(contact) {
    if (onSelectContact) {
      onSelectContact(contact);
    }
  }
  
  function getInitial(name) {
    return name ? name[0].toUpperCase() : '?';
  }
</script>

<div class="contact-list">
  <div class="search-box">
    <input 
      type="text" 
      bind:value={searchQuery} 
      placeholder="🔍 Cari kontak..."
    />
  </div>
  
  <div class="contacts">
    {#if filteredContacts.length === 0}
      <div class="empty-state">
        <p>Belum ada pesan</p>
      </div>
    {:else}
      {#each filteredContacts as contact}
        <div 
          class="contact-item" 
          class:active={selectedContact && selectedContact.phone === contact.phone}
          on:click={() => handleSelect(contact)}
        >
          <div class="contact-avatar">{getInitial(contact.name)}</div>
          <div class="contact-info">
            <div class="contact-name">{contact.name}</div>
            <div class="contact-preview">{contact.lastMessage || 'Tap to view'}</div>
          </div>
          {#if contact.unreadCount > 0}
            <div class="unread-badge">{contact.unreadCount}</div>
          {/if}
        </div>
      {/each}
    {/if}
  </div>
</div>

<style>
  .contact-list {
    display: flex;
    flex-direction: column;
    height: 100%;
    background: #111b21;
    border-right: 1px solid #2a3942;
  }

  .search-box {
    padding: 1rem;
    border-bottom: 1px solid #2a3942;
  }

  .search-box input {
    width: 100%;
    background: #2a3942;
    border: 1px solid #374955;
    border-radius: 8px;
    padding: 0.75rem;
    color: #e9edef;
    font-size: 0.9rem;
  }

  .search-box input:focus {
    outline: none;
    border-color: #25d366;
  }

  .contacts {
    flex: 1;
    overflow-y: auto;
  }

  .contacts::-webkit-scrollbar {
    width: 6px;
  }

  .contacts::-webkit-scrollbar-track {
    background: #111b21;
  }

  .contacts::-webkit-scrollbar-thumb {
    background: #374955;
    border-radius: 3px;
  }

  .empty-state {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 200px;
    color: #8696a0;
  }

  .contact-item {
    display: flex;
    align-items: center;
    gap: 1rem;
    padding: 1rem;
    cursor: pointer;
    border-bottom: 1px solid #2a3942;
    transition: background 0.2s;
  }

  .contact-item:hover {
    background: #202c33;
  }

  .contact-item.active {
    background: #2a3942;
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
    flex-shrink: 0;
  }

  .contact-info {
    flex: 1;
    min-width: 0;
  }

  .contact-name {
    color: #e9edef;
    font-weight: 600;
    margin-bottom: 0.25rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .contact-preview {
    color: #8696a0;
    font-size: 0.85rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .unread-badge {
    background: #25d366;
    color: #111b21;
    font-size: 0.75rem;
    font-weight: 700;
    padding: 0.25rem 0.5rem;
    border-radius: 12px;
    min-width: 20px;
    text-align: center;
  }
</style>
