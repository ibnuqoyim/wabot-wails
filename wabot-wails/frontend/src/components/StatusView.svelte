<script>
  import { SendStatus } from '../../wailsjs/go/main/App.js';
  
  let statusType = 'text'; // 'text' or 'image'
  let message = '';
  let loading = false;
  let result = null;
  let backgroundColor = '#25d366';
  let imageFile = null;
  let imagePreview = '';
  
  const colorPresets = [
    '#25d366', // WhatsApp green
    '#128C7E', // Dark green
    '#075E54', // Darker green
    '#34B7F1', // Blue
    '#9C27B0', // Purple
    '#E91E63', // Pink
    '#FF5722', // Orange
    '#FFC107', // Yellow
    '#4CAF50', // Green
    '#2196F3', // Blue
  ];
  
  async function handleImageSelect(e) {
    const file = e.target.files[0];
    if (!file) return;
    
    if (!file.type.startsWith('image/')) {
      result = { success: false, error: 'File harus berupa gambar' };
      return;
    }
    
    imageFile = file;
    const reader = new FileReader();
    reader.onload = (e) => {
      imagePreview = e.target.result;
    };
    reader.readAsDataURL(file);
  }
  
  function clearImage() {
    imageFile = null;
    imagePreview = '';
  }
  
  async function handlePost() {
    if (!message && statusType === 'text') return;
    if (!imagePreview && statusType === 'image') return;
    
    loading = true;
    result = null;
    
    // For now, only text status is supported
    // Image status will need backend implementation
    if (statusType === 'text') {
      result = await SendStatus(message);
    } else {
      result = { success: false, error: 'Image status coming soon!' };
    }
    
    loading = false;
    
    if (result.success) {
      message = '';
      clearImage();
      setTimeout(() => result = null, 3000);
    }
  }
</script>

<div class="status-container">
  <h2>Post Status WhatsApp</h2>
  
  <div class="form">
    <div class="type-selector">
      <button 
        class="type-btn" 
        class:active={statusType === 'text'} 
        on:click={() => statusType = 'text'}
      >
        📝 Text
      </button>
      <button 
        class="type-btn" 
        class:active={statusType === 'image'} 
        on:click={() => statusType = 'image'}
      >
        🖼️ Image
      </button>
    </div>
    
    {#if statusType === 'text'}
      <div class="color-section">
        <label>Background Color</label>
        <div class="color-picker-wrapper">
          <input type="color" bind:value={backgroundColor} class="color-input" />
          <div class="color-presets">
            {#each colorPresets as color}
              <button 
                class="color-preset" 
                class:active={backgroundColor === color}
                style="background: {color}"
                on:click={() => backgroundColor = color}
              ></button>
            {/each}
          </div>
        </div>
      </div>
      
      <div class="status-preview" style="background: {backgroundColor}">
        <div class="preview-label">Preview:</div>
        <div class="preview-text">{message || 'Status Anda akan muncul di sini...'}</div>
      </div>
    {:else}
      <div class="image-section">
        <label>Upload Gambar</label>
        {#if imagePreview}
          <div class="image-preview-container">
            <img src={imagePreview} alt="Preview" class="image-preview" />
            <button class="remove-image-btn" on:click={clearImage}>✕</button>
          </div>
        {:else}
          <label class="image-upload-label">
            <input type="file" accept="image/*" on:change={handleImageSelect} class="image-input" />
            <div class="upload-placeholder">
              <svg viewBox="0 0 24 24" width="48" height="48" fill="currentColor">
                <path d="M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z"/>
              </svg>
              <p>Klik untuk upload gambar</p>
            </div>
          </label>
        {/if}
      </div>
      
      {#if imagePreview}
        <div class="caption-preview">
          <div class="preview-label">Caption:</div>
          <div class="preview-text">{message || 'Tanpa caption'}</div>
        </div>
      {/if}
    {/if}
    
    <div class="form-group">
      <label>{statusType === 'image' ? 'Caption (Opsional)' : 'Isi Status'}</label>
      <textarea bind:value={message} placeholder={statusType === 'image' ? 'Tambahkan caption...' : 'Apa yang Anda pikirkan?'} maxlength="700" rows="6"></textarea>
      <div class="char-count">{message.length}/700</div>
    </div>
    
    <button class="post-btn" on:click={handlePost} disabled={loading || (!message && statusType === 'text') || (!imagePreview && statusType === 'image')}>
      {loading ? 'Memposting...' : '📢 Post Status'}
    </button>
    
    {#if result}
      <div class="result {result.success ? 'success' : 'error'}">
        {result.success ? '✓ Status berhasil dipost!' : '✗ ' + result.error}
      </div>
    {/if}
  </div>
</div>

<style>
  .status-container {
    height: 100%;
    overflow-y: auto;
    padding: 2rem;
    max-width: 600px;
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

  .type-selector {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.5rem;
    background: #2a3942;
    padding: 0.25rem;
    border-radius: 8px;
  }

  .type-btn {
    background: transparent;
    color: #8696a0;
    border: none;
    padding: 0.75rem;
    border-radius: 6px;
    font-size: 1rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
  }

  .type-btn:hover {
    background: #374955;
    color: #e9edef;
  }

  .type-btn.active {
    background: #25d366;
    color: #111b21;
  }

  .color-section {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .color-picker-wrapper {
    display: flex;
    gap: 1rem;
    align-items: center;
  }

  .color-input {
    width: 60px;
    height: 60px;
    border: 2px solid #374955;
    border-radius: 8px;
    cursor: pointer;
    background: transparent;
  }

  .color-presets {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    flex: 1;
  }

  .color-preset {
    width: 40px;
    height: 40px;
    border-radius: 8px;
    border: 2px solid transparent;
    cursor: pointer;
    transition: all 0.2s;
  }

  .color-preset:hover {
    transform: scale(1.1);
    border-color: #e9edef;
  }

  .color-preset.active {
    border-color: #e9edef;
    box-shadow: 0 0 0 2px #25d366;
  }

  .status-preview, .caption-preview {
    background: #2a3942;
    border-radius: 12px;
    padding: 1.5rem;
    min-height: 150px;
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    text-align: center;
  }

  .caption-preview {
    min-height: auto;
    padding: 1rem;
  }

  .preview-label {
    color: rgba(255, 255, 255, 0.7);
    font-size: 0.85rem;
    margin-bottom: 0.5rem;
  }

  .preview-text {
    color: white;
    line-height: 1.6;
    font-size: 1.1rem;
  }

  .image-section {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .image-upload-label {
    display: block;
    cursor: pointer;
  }

  .image-input {
    display: none;
  }

  .upload-placeholder {
    background: #2a3942;
    border: 2px dashed #374955;
    border-radius: 12px;
    padding: 3rem 2rem;
    text-align: center;
    transition: all 0.2s;
  }

  .upload-placeholder:hover {
    border-color: #25d366;
    background: #374955;
  }

  .upload-placeholder svg {
    color: #8696a0;
    margin-bottom: 1rem;
  }

  .upload-placeholder p {
    color: #8696a0;
    margin: 0;
  }

  .image-preview-container {
    position: relative;
    border-radius: 12px;
    overflow: hidden;
  }

  .image-preview {
    width: 100%;
    max-height: 400px;
    object-fit: contain;
    background: #111b21;
    border-radius: 12px;
  }

  .remove-image-btn {
    position: absolute;
    top: 1rem;
    right: 1rem;
    background: rgba(255, 68, 68, 0.9);
    color: white;
    border: none;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    font-size: 1.25rem;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.2s;
  }

  .remove-image-btn:hover {
    background: #ff4444;
    transform: scale(1.1);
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

  textarea {
    background: #2a3942;
    border: 1px solid #374955;
    border-radius: 8px;
    padding: 0.75rem;
    color: #e9edef;
    font-size: 1rem;
    font-family: inherit;
    resize: vertical;
  }

  textarea:focus {
    outline: none;
    border-color: #25d366;
  }

  .char-count {
    color: #8696a0;
    font-size: 0.85rem;
    text-align: right;
  }

  .post-btn {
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

  .post-btn:hover:not(:disabled) {
    background: #20bd5a;
    transform: translateY(-1px);
  }

  .post-btn:disabled {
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
