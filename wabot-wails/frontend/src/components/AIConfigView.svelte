<script>
  import { onMount } from 'svelte';
  import { GetAIConfig, UpdateAIConfig, GetOllamaModels, TestOllamaConnection } from '../../wailsjs/go/main/App.js';
  
  let config = {
    enabled: false,
    provider: 'ollama',
    ollamaUrl: 'http://localhost:11434',
    openaiKey: '',
    claudeKey: '',
    model: '',
    systemPrompt: '',
    whitelistNums: []
  };
  
  let availableModels = [];
  let newNumber = '';
  let loading = false;
  let testResult = null;
  let saveResult = null;
  
  // Provider-specific models
  const providerModels = {
    ollama: [],
    openai: ['gpt-4', 'gpt-4-turbo-preview', 'gpt-3.5-turbo'],
    claude: ['claude-3-opus-20240229', 'claude-3-sonnet-20240229', 'claude-3-haiku-20240307']
  };
  
  $: {
    // Update available models when provider changes
    if (config.provider === 'ollama') {
      availableModels = providerModels.ollama;
    } else {
      availableModels = providerModels[config.provider] || [];
      if (availableModels.length > 0 && !config.model) {
        config.model = availableModels[0];
      }
    }
  }
  
  onMount(async () => {
    const loadedConfig = await GetAIConfig();
    if (loadedConfig) {
      config = loadedConfig;
    }
  });
  
  async function loadModels() {
    if (config.provider !== 'ollama') return;
    
    loading = true;
    const models = await GetOllamaModels(config.ollamaUrl);
    providerModels.ollama = models;
    availableModels = models;
    loading = false;
  }
  
  async function testConnection() {
    if (config.provider !== 'ollama') {
      testResult = { success: true, message: 'API key will be validated on save' };
      setTimeout(() => testResult = null, 3000);
      return;
    }
    
    loading = true;
    testResult = null;
    testResult = await TestOllamaConnection(config.ollamaUrl);
    loading = false;
    
    if (testResult.success) {
      await loadModels();
    }
    
    setTimeout(() => testResult = null, 3000);
  }
  
  async function saveConfig() {
    loading = true;
    saveResult = null;
    saveResult = await UpdateAIConfig(config);
    loading = false;
    
    setTimeout(() => saveResult = null, 3000);
  }
  
  function addNumber() {
    if (newNumber && !config.whitelistNums.includes(newNumber)) {
      config.whitelistNums = [...config.whitelistNums, newNumber];
      newNumber = '';
    }
  }
  
  function removeNumber(num) {
    config.whitelistNums = config.whitelistNums.filter(n => n !== num);
  }
</script>

<div class="ai-config-container">
  <h2>🤖 AI Auto-Reply Settings</h2>
  
  <div class="form">
    <div class="form-group">
      <label class="toggle-label">
        <input type="checkbox" bind:checked={config.enabled} />
        <span class="toggle-text">Enable AI Auto-Reply</span>
      </label>
    </div>
    
    <div class="form-group">
      <label>AI Provider</label>
      <select bind:value={config.provider}>
        <option value="ollama">🦙 Ollama (Local)</option>
        <option value="openai">🤖 OpenAI</option>
        <option value="claude">🧠 Claude (Anthropic)</option>
      </select>
    </div>
    
    {#if config.provider === 'ollama'}
      <div class="form-group">
        <label>Ollama URL</label>
        <div class="input-with-button">
          <input type="text" bind:value={config.ollamaUrl} placeholder="http://localhost:11434" />
          <button class="test-btn" on:click={testConnection} disabled={loading}>
            {loading ? '...' : '🔌 Test'}
          </button>
        </div>
      </div>
    {:else if config.provider === 'openai'}
      <div class="form-group">
        <label>OpenAI API Key</label>
        <input type="password" bind:value={config.openaiKey} placeholder="sk-..." />
        <p class="hint">Get your API key from <a href="https://platform.openai.com/api-keys" target="_blank">platform.openai.com</a></p>
      </div>
    {:else if config.provider === 'claude'}
      <div class="form-group">
        <label>Claude API Key</label>
        <input type="password" bind:value={config.claudeKey} placeholder="sk-ant-..." />
        <p class="hint">Get your API key from <a href="https://console.anthropic.com/" target="_blank">console.anthropic.com</a></p>
      </div>
    {/if}
    
    {#if testResult}
      <div class="result {testResult.success ? 'success' : 'error'}">
        {testResult.success ? '✓ ' + testResult.message : '✗ ' + testResult.error}
      </div>
    {/if}
    
    <div class="form-group">
      <label>Model</label>
      <select bind:value={config.model} disabled={config.provider === 'ollama' && availableModels.length === 0}>
        {#if config.provider === 'ollama' && availableModels.length === 0}
          <option value={config.model}>{config.model || 'llama2'}</option>
        {:else}
          {#each availableModels as model}
            <option value={model}>{model}</option>
          {/each}
        {/if}
      </select>
      {#if config.provider === 'ollama' && availableModels.length === 0}
        <p class="hint">Test connection to load available models</p>
      {/if}
    </div>
    
    <div class="form-group">
      <label>System Prompt (AI Instructions)</label>
      <textarea 
        bind:value={config.systemPrompt} 
        placeholder="You are a helpful assistant. Always respond in a friendly and professional manner."
        rows="4"
      ></textarea>
      <p class="hint">
        Custom instructions for the AI. Examples:
        <br/>• "Always respond in Indonesian language"
        <br/>• "You are a customer service bot. Be polite and professional"
        <br/>• "Keep responses short and concise"
      </p>
    </div>
    
    <div class="whitelist-section">
      <h3>Number Whitelist</h3>
      <p class="description">Only these numbers will receive AI auto-replies</p>
      
      <div class="add-number">
        <input 
          type="text" 
          bind:value={newNumber} 
          placeholder="628123456789" 
          on:keypress={(e) => e.key === 'Enter' && addNumber()}
        />
        <button class="add-btn" on:click={addNumber}>➕ Add</button>
      </div>
      
      <div class="whitelist-items">
        {#if config.whitelistNums.length === 0}
          <div class="empty-state">
            <p>No numbers in whitelist</p>
          </div>
        {:else}
          {#each config.whitelistNums as num}
            <div class="whitelist-item">
              <span class="number">{num}</span>
              <button class="remove-btn" on:click={() => removeNumber(num)}>✕</button>
            </div>
          {/each}
        {/if}
      </div>
    </div>
    
    <button class="save-btn" on:click={saveConfig} disabled={loading}>
      {loading ? 'Saving...' : '💾 Save Settings'}
    </button>
    
    {#if saveResult}
      <div class="result {saveResult.success ? 'success' : 'error'}">
        {saveResult.success ? '✓ Settings saved!' : '✗ ' + saveResult.error}
      </div>
    {/if}
  </div>
</div>

<style>
  .ai-config-container {
    height: 100%;
    overflow-y: auto;
    padding: 2rem;
    max-width: 700px;
    margin: 0 auto;
  }

  h2 {
    margin: 0 0 1.5rem 0;
    color: #e9edef;
  }

  h3 {
    margin: 0 0 0.5rem 0;
    color: #e9edef;
    font-size: 1.1rem;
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

  .toggle-label {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    cursor: pointer;
    padding: 1rem;
    background: #202c33;
    border-radius: 8px;
    transition: background 0.2s;
  }

  .toggle-label:hover {
    background: #2a3942;
  }

  .toggle-label input[type="checkbox"] {
    width: 48px;
    height: 24px;
    cursor: pointer;
  }

  .toggle-text {
    color: #e9edef;
    font-size: 1rem;
    font-weight: 600;
  }

  .input-with-button {
    display: flex;
    gap: 0.5rem;
  }

  input[type="text"], input[type="password"], select, textarea {
    background: #2a3942;
    border: 1px solid #374955;
    border-radius: 8px;
    padding: 0.75rem;
    color: #e9edef;
    font-size: 1rem;
    font-family: inherit;
  }

  input[type="text"], input[type="password"] {
    flex: 1;
  }

  textarea {
    width: 100%;
    resize: vertical;
    min-height: 100px;
  }

  input:focus, select:focus, textarea:focus {
    outline: none;
    border-color: #25d366;
  }

  select:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .hint {
    color: #8696a0;
    font-size: 0.85rem;
    margin: 0;
  }

  .hint a {
    color: #25d366;
    text-decoration: none;
  }

  .hint a:hover {
    text-decoration: underline;
  }

  .test-btn, .add-btn {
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

  .test-btn:hover:not(:disabled), .add-btn:hover {
    background: #374955;
  }

  .test-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .whitelist-section {
    background: #202c33;
    padding: 1.5rem;
    border-radius: 12px;
  }

  .description {
    color: #8696a0;
    font-size: 0.9rem;
    margin: 0 0 1rem 0;
  }

  .add-number {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 1rem;
  }

  .whitelist-items {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    max-height: 300px;
    overflow-y: auto;
  }

  .empty-state {
    text-align: center;
    padding: 2rem;
    color: #8696a0;
  }

  .whitelist-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    background: #2a3942;
    padding: 0.75rem 1rem;
    border-radius: 8px;
  }

  .number {
    color: #e9edef;
    font-family: monospace;
  }

  .remove-btn {
    background: #ff4444;
    color: white;
    border: none;
    width: 28px;
    height: 28px;
    border-radius: 50%;
    cursor: pointer;
    font-size: 1rem;
    transition: all 0.2s;
  }

  .remove-btn:hover {
    background: #cc0000;
    transform: scale(1.1);
  }

  .save-btn {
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

  .save-btn:hover:not(:disabled) {
    background: #20bd5a;
    transform: translateY(-1px);
  }

  .save-btn:disabled {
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
