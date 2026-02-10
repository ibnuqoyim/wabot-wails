<script>
  import { onMount, onDestroy } from 'svelte';
  import { GetConnectionStatus, Login, Logout, GetMessages } from '../wailsjs/go/main/App.js';
  import LoginView from './components/LoginView.svelte';
  import MessageView from './components/MessageView.svelte';
  import SendMessageView from './components/SendMessageView.svelte';
  import StatusView from './components/StatusView.svelte';
  import ScheduleView from './components/ScheduleView.svelte';
  import AIConfigView from './components/AIConfigView.svelte';
  import KnowledgeView from './components/KnowledgeView.svelte';
  import ContactView from './components/ContactView.svelte';

  let connectionStatus = 'disconnected';
  let messages = [];
  let currentView = 'messages';
  let statusInterval;
  let messageInterval;

  onMount(async () => {
    await checkStatus();
    statusInterval = setInterval(checkStatus, 2000);
    messageInterval = setInterval(async () => {
      if (connectionStatus === 'connected') {
        await fetchMessages();
      }
    }, 3000);
  });

  onDestroy(() => {
    if (statusInterval) clearInterval(statusInterval);
    if (messageInterval) clearInterval(messageInterval);
  });

  async function checkStatus() {
    try {
      connectionStatus = await GetConnectionStatus();
    } catch (error) {
      console.error('Failed to get status:', error);
    }
  }

  async function fetchMessages() {
    try {
      messages = await GetMessages();
    } catch (error) {
      console.error('Failed to get messages:', error);
    }
  }

  async function handleLogin(qrCode) {
    connectionStatus = 'connecting';
  }

  async function handleLogout() {
    try {
      await Logout();
      connectionStatus = 'disconnected';
      messages = [];
      currentView = 'messages';
    } catch (error) {
      console.error('Failed to logout:', error);
    }
  }
</script>

<main>
  <div class="header">
    <h1>WhatsApp Bot</h1>
    <div class="status-badge {connectionStatus}">
      {#if connectionStatus === 'connected'}
        ✓ Connected
      {:else if connectionStatus === 'connecting'}
        ⏳ Connecting...
      {:else}
        ○ Disconnected
      {/if}
    </div>
  </div>

  {#if connectionStatus === 'connected'}
    <div class="tabs">
      <button class="tab" class:active={currentView === 'messages'} on:click={() => currentView = 'messages'}>
        <span class="tab-icon">📨</span>
        <span class="tab-label">Pesan Masuk</span>
      </button>
      <button class="tab" class:active={currentView === 'send'} on:click={() => currentView = 'send'}>
        <span class="tab-icon">✉️</span>
        <span class="tab-label">Kirim Pesan</span>
      </button>
      <button class="tab" class:active={currentView === 'status'} on:click={() => currentView = 'status'}>
        <span class="tab-icon">📢</span>
        <span class="tab-label">Status</span>
      </button>
      <button class="tab" class:active={currentView === 'schedule'} on:click={() => currentView = 'schedule'}>
        <span class="tab-icon">⏰</span>
        <span class="tab-label">Jadwal</span>
      </button>
      <button class="tab" class:active={currentView === 'ai'} on:click={() => currentView = 'ai'}>
        <span class="tab-icon">🤖</span>
        <span class="tab-label">AI Config</span>
      </button>
      <button class="tab" class:active={currentView === 'knowledge'} on:click={() => currentView = 'knowledge'}>
        <span class="tab-icon">📚</span>
        <span class="tab-label">Knowledge</span>
      </button>
      <button class="tab" class:active={currentView === 'contacts'} on:click={() => currentView = 'contacts'}>
        <span class="tab-icon">👥</span>
        <span class="tab-label">Contacts</span>
      </button>
      <button class="logout-btn" on:click={handleLogout}>
        <span class="tab-icon">🚪</span>
        <span class="tab-label">Logout</span>
      </button>
    </div>

    <div class="content">
      {#if currentView === 'messages'}
        <MessageView {messages} on:logout={handleLogout} />
      {:else if currentView === 'send'}
        <SendMessageView />
      {:else if currentView === 'status'}
        <StatusView />
      {:else if currentView === 'schedule'}
        <ScheduleView />
      {:else if currentView === 'ai'}
        <AIConfigView />
      {:else if currentView === 'knowledge'}
        <KnowledgeView />
      {:else if currentView === 'contacts'}
        <ContactView />
      {/if}
    </div>
  {:else}
    <div class="content">
      <LoginView {connectionStatus} on:login={handleLogin} />
    </div>
  {/if}
</main>

<style>
  :global(body) {
    margin: 0;
    padding: 0;
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
    background: #111b21;
    color: #e9edef;
  }

  main {
    height: 100vh;
    display: flex;
    flex-direction: column;
  }

  .header {
    background: #202c33;
    padding: 1rem 1.5rem;
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-bottom: 1px solid #2a3942;
  }

  h1 {
    margin: 0;
    font-size: 1.5rem;
    font-weight: 600;
    color: #e9edef;
  }

  .status-badge {
    padding: 0.5rem 1rem;
    border-radius: 20px;
    font-size: 0.875rem;
    font-weight: 500;
  }

  .status-badge.connected {
    background: #25d366;
    color: #111b21;
  }

  .status-badge.connecting {
    background: #ffa500;
    color: #111b21;
  }

  .status-badge.disconnected {
    background: #667781;
    color: #e9edef;
  }

  .tabs {
    display: flex;
    background: #202c33;
    border-bottom: 1px solid #2a3942;
    overflow-x: auto;
  }

  .tab {
    flex: 1;
    min-width: 120px;
    padding: 1rem;
    background: transparent;
    border: none;
    border-bottom: 3px solid transparent;
    color: #8696a0;
    cursor: pointer;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
  }

  .tab:hover {
    background: #2a3942;
    color: #e9edef;
  }

  .tab.active {
    color: #25d366;
    border-bottom-color: #25d366;
  }

  .tab-icon {
    font-size: 1.25rem;
  }

  .tab-label {
    font-size: 0.9rem;
    font-weight: 500;
  }

  .content {
    flex: 1;
    overflow: hidden;
  }
</style>
