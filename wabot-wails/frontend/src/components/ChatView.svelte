<script>
  import { onMount } from 'svelte';
  import { SendMessage } from '../../wailsjs/go/main/App.js';
  import MessageBubble from './MessageBubble.svelte';
  
  export let contact;
  export let messages = [];
  export let currentUserJID = '';
  
  let replyText = '';
  let loading = false;
  let messagesContainer;
  let previousMessageCount = 0;
  
  $: contactMessages = messages.filter(m => 
    m.from === contact.phone || m.from.includes(contact.phone.replace('628', '628'))
  );
  
  // Only auto-scroll when new messages arrive, not on every update
  $: if (contactMessages.length > previousMessageCount) {
    previousMessageCount = contactMessages.length;
    setTimeout(scrollToBottom, 100);
  }
  
  function scrollToBottom() {
    if (messagesContainer) {
      messagesContainer.scrollTop = messagesContainer.scrollHeight;
    }
  }
  
  async function handleSend() {
    if (!replyText.trim()) return;
    
    loading = true;
    const result = await SendMessage(contact.phone, replyText);
    
    if (result.success) {
      replyText = '';
    }
    
    loading = false;
  }
  
  function handleKeyPress(e) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  }
  
  function getInitial(name) {
    return name ? name[0].toUpperCase() : '?';
  }
</script>

<div class="chat-view">
  <div class="chat-header">
    <div class="contact-avatar">{getInitial(contact.name)}</div>
    <div class="contact-info">
      <div class="contact-name">{contact.name}</div>
      <div class="contact-phone">{contact.phone}</div>
    </div>
  </div>
  
  <div class="messages-container" bind:this={messagesContainer}>
    {#if contactMessages.length === 0}
      <div class="empty-chat">
        <p>Belum ada pesan dengan {contact.name}</p>
      </div>
    {:else}
      {#each contactMessages as message}
        <!-- Use isFromMe to determine if message is from bot (right) or customer (left) -->
        <MessageBubble {message} isOwn={message.isFromMe} />
      {/each}
    {/if}
  </div>
  
  <div class="reply-box">
    <textarea
      bind:value={replyText}
      on:keypress={handleKeyPress}
      placeholder="Ketik pesan..."
      rows="1"
      disabled={loading}
    ></textarea>
    <button 
      class="send-btn" 
      on:click={handleSend} 
      disabled={loading || !replyText.trim()}
    >
      {loading ? '...' : '📤'}
    </button>
  </div>
</div>

<style>
  .chat-view {
    display: flex;
    flex-direction: column;
    height: 100%;
    max-height: calc(100vh - 140px); /* Account for app header + tabs */
    background: #0b141a;
  }

  .chat-header {
    display: flex;
    align-items: center;
    gap: 1rem;
    padding: 1rem;
    background: #202c33;
    border-bottom: 1px solid #2a3942;
  }

  .contact-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background: linear-gradient(135deg, #25d366, #20bd5a);
    color: #111b21;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    font-size: 1.1rem;
  }

  .contact-info {
    flex: 1;
  }

  .contact-name {
    color: #e9edef;
    font-weight: 600;
    margin-bottom: 0.125rem;
  }

  .contact-phone {
    color: #8696a0;
    font-size: 0.85rem;
  }

  .messages-container {
    flex: 1;
    overflow-y: auto;
    padding: 1rem;
    padding-bottom: 2rem; /* Extra space at bottom to prevent cutoff */
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    min-height: 0; /* Fix for flexbox scrolling */
  }
  .messages-container::-webkit-scrollbar {
    width: 6px;
  }

  .messages-container::-webkit-scrollbar-track {
    background: #0b141a;
  }

  .messages-container::-webkit-scrollbar-thumb {
    background: #374955;
    border-radius: 3px;
  }

  .empty-chat {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 100%;
    color: #8696a0;
  }

  .reply-box {
    display: flex;
    gap: 0.5rem;
    padding: 1rem;
    background: #202c33;
    border-top: 1px solid #2a3942;
    flex-shrink: 0; /* Prevent reply box from being compressed */
  }

  textarea {
    flex: 1;
    background: #2a3942;
    border: 1px solid #374955;
    border-radius: 8px;
    padding: 0.75rem;
    color: #e9edef;
    font-size: 1rem;
    font-family: inherit;
    resize: none;
    max-height: 120px;
  }

  textarea:focus {
    outline: none;
    border-color: #25d366;
  }

  textarea:disabled {
    opacity: 0.5;
  }

  .send-btn {
    background: #25d366;
    color: #111b21;
    border: none;
    width: 48px;
    height: 48px;
    border-radius: 50%;
    font-size: 1.25rem;
    cursor: pointer;
    transition: all 0.2s;
    flex-shrink: 0;
  }

  .send-btn:hover:not(:disabled) {
    background: #20bd5a;
    transform: scale(1.05);
  }

  .send-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
</style>
