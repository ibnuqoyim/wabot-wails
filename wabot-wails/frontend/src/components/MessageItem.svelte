<script>
  export let message;

  function formatTimestamp(timestamp) {
    const date = new Date(timestamp * 1000);
    const now = new Date();
    
    // If today, show time only
    if (date.toDateString() === now.toDateString()) {
      return date.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' });
    }
    
    // If this year, show date and time without year
    if (date.getFullYear() === now.getFullYear()) {
      return date.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
    }
    
    // Otherwise show full date and time
    return date.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' });
  }

  function getInitials(name) {
    return name.split(' ').map(n => n[0]).join('').substring(0, 2).toUpperCase();
  }

  function getAvatarColor(name) {
    const colors = [
      '#e91e63', '#9c27b0', '#673ab7', '#3f51b5', '#2196f3',
      '#00bcd4', '#009688', '#4caf50', '#ff9800', '#ff5722'
    ];
    const index = name.split('').reduce((acc, char) => acc + char.charCodeAt(0), 0) % colors.length;
    return colors[index];
  }
</script>

<div class="message-item">
  <div class="avatar" style="background-color: {getAvatarColor(message.fromName)}">
    {getInitials(message.fromName)}
  </div>
  
  <div class="message-content">
    <div class="message-header">
      <span class="sender-name">{message.fromName}</span>
      {#if message.isGroup}
        <span class="group-badge">Group</span>
      {/if}
      <span class="timestamp">{formatTimestamp(message.timestamp)}</span>
    </div>
    <div class="message-text">{message.text}</div>
    <div class="message-from">{message.from}</div>
  </div>
</div>

<style>
  .message-item {
    display: flex;
    gap: 1rem;
    padding: 1rem;
    background: #202c33;
    border-radius: 12px;
    margin-bottom: 0.75rem;
    transition: all 0.2s;
  }

  .message-item:hover {
    background: #2a3942;
    transform: translateX(4px);
  }

  .avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
    font-weight: 600;
    font-size: 1rem;
    flex-shrink: 0;
  }

  .message-content {
    flex: 1;
    min-width: 0;
  }

  .message-header {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    margin-bottom: 0.5rem;
  }

  .sender-name {
    font-weight: 600;
    color: #e9edef;
    font-size: 1rem;
  }

  .group-badge {
    background: #25d366;
    color: #111b21;
    padding: 0.125rem 0.5rem;
    border-radius: 10px;
    font-size: 0.75rem;
    font-weight: 600;
  }

  .timestamp {
    margin-left: auto;
    color: #8696a0;
    font-size: 0.8rem;
  }

  .message-text {
    color: #e9edef;
    line-height: 1.5;
    word-wrap: break-word;
    margin-bottom: 0.25rem;
  }

  .message-from {
    color: #8696a0;
    font-size: 0.8rem;
    font-family: monospace;
  }
</style>
