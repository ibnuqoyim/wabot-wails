<script>
  import { onMount } from 'svelte';
  import { 
    GetKnowledgeFiles, 
    SaveKnowledgeFile, 
    UpdateKnowledgeFile, 
    DeleteKnowledgeFile,
    GetKeywords,
    SaveKeyword,
    DeleteKeyword,
    LinkKeywordToFile,
    UnlinkKeywordFromFile,
    GetKeywordsForFile
  } from '../../wailsjs/go/main/App.js';
  
  let activeTab = 'files';
  let files = [];
  let keywords = [];
  let loading = false;
  let error = null;
  
  // File management
  let editingFile = null;
  let newFileName = '';
  let newFileContent = '';
  let showFileModal = false;
  
  // Keyword management
  let newKeyword = '';
  let editingKeywords = {};
  
  onMount(async () => {
    await loadData();
  });
  
  async function loadData() {
    loading = true;
    error = null;
    
    try {
      files = await GetKnowledgeFiles();
      keywords = await GetKeywords();
      console.log('Loaded files:', files.length);
      console.log('Loaded keywords:', keywords);
    } catch (err) {
      error = err.message || 'Failed to load data';
      console.error('Load data error:', err);
    } finally {
      loading = false;
    }
  }
  
  // File operations
  function openFileModal(file = null) {
    editingFile = file;
    if (file) {
      newFileName = file.name;
      newFileContent = file.content;
    } else {
      newFileName = '';
      newFileContent = '';
    }
    showFileModal = true;
  }
  
  function closeFileModal() {
    showFileModal = false;
    editingFile = null;
    newFileName = '';
    newFileContent = '';
  }
  
  async function saveFile() {
    if (!newFileName || !newFileContent) {
      alert('Please fill in both name and content');
      return;
    }
    
    try {
      if (editingFile) {
        await UpdateKnowledgeFile(editingFile.id, newFileName, newFileContent);
      } else {
        await SaveKnowledgeFile(newFileName, newFileContent);
      }
      closeFileModal();
      await loadData();
    } catch (err) {
      alert('Failed to save file: ' + err.message);
    }
  }
  
  async function deleteFile(id) {
    if (!confirm('Are you sure you want to delete this file?')) return;
    
    try {
      await DeleteKnowledgeFile(id);
      await loadData();
    } catch (err) {
      alert('Failed to delete file: ' + err.message);
    }
  }
  
  // Keyword operations
  async function addKeyword() {
    if (!newKeyword.trim()) return;
    
    try {
      const result = await SaveKeyword(newKeyword.trim());
      console.log('Keyword saved:', result);
      newKeyword = '';
      await loadData();
      console.log('Keywords after reload:', keywords);
    } catch (err) {
      console.error('Failed to add keyword:', err);
      alert('Failed to add keyword: ' + err.message);
    }
  }
  
  async function deleteKeywordItem(id) {
    if (!confirm('Are you sure you want to delete this keyword?')) return;
    
    try {
      await DeleteKeyword(id);
      await loadData();
    } catch (err) {
      alert('Failed to delete keyword: ' + err.message);
    }
  }
  
  // Keyword-file mapping
  async function toggleKeywordForFile(keywordId, fileId, currentlyLinked) {
    try {
      if (currentlyLinked) {
        await UnlinkKeywordFromFile(keywordId, fileId);
      } else {
        await LinkKeywordToFile(keywordId, fileId);
      }
      await loadData();
    } catch (err) {
      alert('Failed to update mapping: ' + err.message);
    }
  }
  
  async function openKeywordEditor(file) {
    const fileKeywords = await GetKeywordsForFile(file.id);
    editingKeywords[file.id] = fileKeywords.map(k => k.id);
    editingKeywords = {...editingKeywords};
  }
  
  function isKeywordLinked(fileId, keywordId) {
    const file = files.find(f => f.id === fileId);
    if (!file || !file.keywords) return false;
    return file.keywords.some(k => {
      const kw = keywords.find(keyword => keyword.keyword === k);
      return kw && kw.id === keywordId;
    });
  }
</script>

<div class="knowledge-view">
  <div class="header">
    <h2>📚 Knowledge Base</h2>
    <p class="description">Manage knowledge files and keywords for AI context</p>
  </div>

  <div class="tabs">
    <button 
      class:active={activeTab === 'files'} 
      on:click={() => activeTab = 'files'}
    >
      📄 Files ({files.length})
    </button>
    <button 
      class:active={activeTab === 'keywords'} 
      on:click={() => activeTab = 'keywords'}
    >
      🏷️ Keywords ({keywords.length})
    </button>
    <button 
      class:active={activeTab === 'mappings'} 
      on:click={() => activeTab = 'mappings'}
    >
      🔗 Mappings
    </button>
  </div>

  {#if error}
    <div class="error">{error}</div>
  {/if}

  {#if loading}
    <div class="loading">Loading...</div>
  {:else}
    {#if activeTab === 'files'}
      <div class="tab-content">
        <button class="btn-primary" on:click={() => openFileModal()}>
          + Add New File
        </button>

        <div class="file-list">
          {#each files as file}
            <div class="file-card">
              <div class="file-header">
                <h3>{file.name}</h3>
                <div class="file-actions">
                  <button class="btn-small" on:click={() => openFileModal(file)}>Edit</button>
                  <button class="btn-small btn-danger" on:click={() => deleteFile(file.id)}>Delete</button>
                </div>
              </div>
              <div class="file-meta">
                <span>Keywords: {file.keywords?.join(', ') || 'None'}</span>
              </div>
              <div class="file-preview">
                {file.content.substring(0, 150)}{file.content.length > 150 ? '...' : ''}
              </div>
            </div>
          {/each}
          
          {#if files.length === 0}
            <div class="empty-state">
              <p>No knowledge files yet. Add one to get started!</p>
            </div>
          {/if}
        </div>
      </div>
    {:else if activeTab === 'keywords'}
      <div class="tab-content">
        <div class="keyword-input">
          <input 
            type="text" 
            bind:value={newKeyword} 
            placeholder="Enter keyword (e.g., product, order, price)"
            on:keypress={(e) => e.key === 'Enter' && addKeyword()}
          />
          <button class="btn-primary" on:click={addKeyword}>Add Keyword</button>
        </div>

        <div class="keyword-list">
          {#each keywords as keyword}
            <div class="keyword-card">
              <div class="keyword-content">
                <span class="keyword-name">{keyword.keyword}</span>
                <span class="keyword-count">{keyword.fileCount} file(s)</span>
              </div>
              <button class="btn-small btn-danger" on:click={() => deleteKeywordItem(keyword.id)}>
                Delete
              </button>
            </div>
          {/each}
          
          {#if keywords.length === 0}
            <div class="empty-state">
              <p>No keywords yet. Add one to start organizing your knowledge!</p>
            </div>
          {/if}
        </div>
      </div>
    {:else}
      <div class="tab-content">
        <div class="mapping-grid">
          <table>
            <thead>
              <tr>
                <th>File \ Keyword</th>
                {#each keywords as keyword}
                  <th>{keyword.keyword}</th>
                {/each}
              </tr>
            </thead>
            <tbody>
              {#each files as file}
                <tr>
                  <td class="file-name">{file.name}</td>
                  {#each keywords as keyword}
                    <td class="checkbox-cell">
                      <input 
                        type="checkbox" 
                        checked={isKeywordLinked(file.id, keyword.id)}
                        on:change={() => toggleKeywordForFile(keyword.id, file.id, isKeywordLinked(file.id, keyword.id))}
                      />
                    </td>
                  {/each}
                </tr>
              {/each}
            </tbody>
          </table>
          
          {#if files.length === 0 || keywords.length === 0}
            <div class="empty-state">
              <p>Add files and keywords first to create mappings</p>
            </div>
          {/if}
        </div>
      </div>
    {/if}
  {/if}
</div>

{#if showFileModal}
  <div class="modal-overlay" on:click={closeFileModal}>
    <div class="modal" on:click|stopPropagation>
      <h3>{editingFile ? 'Edit File' : 'New File'}</h3>
      
      <div class="form-group">
        <label>File Name</label>
        <input type="text" bind:value={newFileName} placeholder="e.g., product_info" />
      </div>
      
      <div class="form-group">
        <label>Content</label>
        <textarea bind:value={newFileContent} rows="15" placeholder="Enter knowledge content..."></textarea>
      </div>
      
      <div class="modal-actions">
        <button class="btn-secondary" on:click={closeFileModal}>Cancel</button>
        <button class="btn-primary" on:click={saveFile}>Save</button>
      </div>
    </div>
  </div>
{/if}

<style>
  .knowledge-view {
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

  .tabs {
    display: flex;
    gap: 1rem;
    margin-bottom: 2rem;
    border-bottom: 2px solid #374955;
  }

  .tabs button {
    background: none;
    border: none;
    color: #8696a0;
    padding: 1rem 1.5rem;
    cursor: pointer;
    font-size: 1rem;
    border-bottom: 2px solid transparent;
    margin-bottom: -2px;
    transition: all 0.2s;
  }

  .tabs button:hover {
    color: #e9edef;
  }

  .tabs button.active {
    color: #25d366;
    border-bottom-color: #25d366;
  }

  .tab-content {
    animation: fadeIn 0.3s;
  }

  @keyframes fadeIn {
    from { opacity: 0; }
    to { opacity: 1; }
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

  .file-list, .keyword-list {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    margin-top: 1rem;
    flex: 1;
    overflow-y: auto;
    max-height: 60vh;
    padding-right: 0.5rem;
  }

  .file-list::-webkit-scrollbar,
  .keyword-list::-webkit-scrollbar {
    width: 6px;
  }

  .file-list::-webkit-scrollbar-track,
  .keyword-list::-webkit-scrollbar-track {
    background: #0b141a;
  }

  .file-list::-webkit-scrollbar-thumb,
  .keyword-list::-webkit-scrollbar-thumb {
    background: #374955;
    border-radius: 3px;
  }

  .file-card, .keyword-card {
    background: #202c33;
    border-radius: 8px;
    padding: 1.5rem;
  }

  .file-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 0.5rem;
  }

  .file-header h3 {
    margin: 0;
    color: #e9edef;
  }

  .file-actions {
    display: flex;
    gap: 0.5rem;
  }

  .file-meta {
    color: #8696a0;
    font-size: 0.875rem;
    margin-bottom: 0.5rem;
  }

  .file-preview {
    color: #adbac1;
    font-size: 0.875rem;
    line-height: 1.5;
  }

  .keyword-card {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .keyword-content {
    display: flex;
    gap: 1rem;
    align-items: center;
  }

  .keyword-name {
    color: #e9edef;
    font-weight: 500;
  }

  .keyword-count {
    color: #8696a0;
    font-size: 0.875rem;
  }

  .keyword-input {
    display: flex;
    gap: 1rem;
    margin-bottom: 1rem;
  }

  .keyword-input input {
    flex: 1;
    background: #2a3942;
    border: 1px solid #374955;
    border-radius: 8px;
    padding: 0.75rem;
    color: #e9edef;
    font-size: 1rem;
  }

  .mapping-grid {
    overflow-x: auto;
    overflow-y: auto;
    max-height: 60vh;
  }

  .mapping-grid::-webkit-scrollbar {
    width: 6px;
    height: 6px;
  }

  .mapping-grid::-webkit-scrollbar-track {
    background: #0b141a;
  }

  .mapping-grid::-webkit-scrollbar-thumb {
    background: #374955;
    border-radius: 3px;
  }

  table {
    width: 100%;
    border-collapse: collapse;
    background: #202c33;
    border-radius: 8px;
    overflow: hidden;
  }

  th, td {
    padding: 1rem;
    text-align: left;
    border-bottom: 1px solid #374955;
  }

  th {
    background: #2a3942;
    color: #e9edef;
    font-weight: 500;
  }

  td {
    color: #adbac1;
  }

  .file-name {
    font-weight: 500;
    color: #e9edef;
  }

  .checkbox-cell {
    text-align: center;
  }

  .checkbox-cell input[type="checkbox"] {
    width: 20px;
    height: 20px;
    cursor: pointer;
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
    margin: 0 0 1.5rem 0;
    color: #e9edef;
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

  .form-group input,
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

  .form-group input:focus,
  .form-group textarea:focus {
    outline: none;
    border-color: #25d366;
  }

  .modal-actions {
    display: flex;
    gap: 1rem;
    justify-content: flex-end;
  }
</style>
