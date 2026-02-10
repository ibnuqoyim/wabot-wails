<script>
  import { onMount } from 'svelte';
  import { GetMessages } from '../../wailsjs/go/main/App.js';
  import ContactList from './ContactList.svelte';
  import ChatView from './ChatView.svelte';
  
  let messages = [];
  let contacts = [];
  let selectedContact = null;
  let currentUserJID = '';
  
  onMount(async () => {
    await loadMessages();
    // Poll for new messages every 2 seconds
    setInterval(loadMessages, 2000);
  });
  
  async function loadMessages() {
    const newMessages = await GetMessages();
    if (newMessages && newMessages.length > 0) {
      messages = newMessages;
      updateContacts();
    }
  }
  
  
  function updateContacts() {
    // Group messages by phone number (supports multi-device)
    const contactMap = new Map();
    
    messages.forEach(msg => {
      // Use phoneNumber for grouping (works for both JID and LID)
      const groupKey = msg.phoneNumber || msg.from; // Fallback to from if phoneNumber not available
      
      if (!contactMap.has(groupKey)) {
        contactMap.set(groupKey, {
          phone: msg.from, // Keep original from for sending
          name: msg.fromName || groupKey,
          lastMessage: msg.text,
          unreadCount: 0,
          messages: []
        });
      }
      
      const contact = contactMap.get(groupKey);
      contact.lastMessage = msg.text;
      contact.messages.push(msg);
    });
    
    contacts = Array.from(contactMap.values());
    
    // Auto-select first contact if none selected
    if (!selectedContact && contacts.length > 0) {
      selectedContact = contacts[0];
    }
  }
  
  function handleSelectContact(contact) {
    selectedContact = contact;
  }
</script>

<div class="message-view">
  <ContactList 
    {contacts} 
    {selectedContact} 
    onSelectContact={handleSelectContact}
  />
  
  {#if selectedContact}
    <ChatView 
      contact={selectedContact} 
      {messages}
      {currentUserJID}
    />
  {:else}
    <div class="no-selection">
      <div class="empty-icon">💬</div>
      <p>Pilih kontak untuk melihat percakapan</p>
    </div>
  {/if}
</div>

<style>
  .message-view {
    display: grid;
    grid-template-columns: 350px 1fr;
    height: 100%;
    overflow: hidden;
  }

  .no-selection {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100%;
    background: #0b141a;
    color: #8696a0;
  }

  .empty-icon {
    font-size: 4rem;
    margin-bottom: 1rem;
    opacity: 0.5;
  }

  .no-selection p {
    margin: 0;
    font-size: 1.1rem;
  }
</style>
