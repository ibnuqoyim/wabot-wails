<script>
  export let message;
  export let isOwn = false;
  
  function formatTime(timestamp) {
    const date = new Date(timestamp * 1000);
    return date.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' });
  }
  
  function getMessageIcon(type) {
    const icons = {
      image: '🖼️',
      video: '🎥',
      audio: '🎵',
      document: '📄',
      sticker: '😀',
      contact: '👤',
      location: '📍'
    };
    return icons[type] || '';
  }
</script>

<div class="message-bubble" class:own={isOwn}>
  <div class="bubble-content">
    {#if message.type !== 'text' && message.type !== 'unsupported'}
      <div class="message-icon">{getMessageIcon(message.type)}</div>
    {/if}
    <div class="message-text">{message.text}</div>
    <div class="message-time">{formatTime(message.timestamp)}</div>
  </div>
</div>

<style>
  .message-bubble {
    display: flex;
    margin-bottom: 0.5rem;
    animation: slideIn 0.2s ease-out;
  }

  @keyframes slideIn {
    from {
      opacity: 0;
      transform: translateY(10px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }

  .message-bubble.own {
    justify-content: flex-end;
  }

  .bubble-content {
    max-width: 65%;
    padding: 0.75rem 1rem;
    border-radius: 8px;
    position: relative;
    word-wrap: break-word;
  }

  .message-bubble:not(.own) .bubble-content {
    background: #202c33;
    color: #e9edef;
    border-bottom-left-radius: 2px;
  }

  .message-bubble.own .bubble-content {
    background: linear-gradient(135deg, #25d366, #20bd5a); /* Green for bot */
    color: #111b21; /* Dark text on green */
    border-bottom-right-radius: 2px;
  }

  .message-icon {
    font-size: 1.5rem;
    margin-bottom: 0.25rem;
  }

  .message-text {
    line-height: 1.5;
    margin-bottom: 0.25rem;
  }

  .message-time {
    font-size: 0.7rem;
    color: #8696a0;
    text-align: right;
  }

  .message-bubble.own .message-time {
    color: #0b141a; /* Darker time on green background */
  }
</style>
