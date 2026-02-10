<script>
  import { onMount } from 'svelte';
  import { ScheduleMessage, ScheduleStatus, GetScheduledTasks, DeleteScheduledTask } from '../../wailsjs/go/main/App.js';
  
  let taskType = 'message';
  let phone = '';
  let message = '';
  let scheduledDate = '';
  let scheduledTime = '';
  let tasks = [];
  let loading = false;
  let result = null;
  
  onMount(async () => {
    await loadTasks();
    setInterval(loadTasks, 5000); // Refresh every 5 seconds
  });
  
  async function loadTasks() {
    tasks = await GetScheduledTasks();
  }
  
  async function handleSchedule() {
    if (!message || !scheduledDate || !scheduledTime) return;
    if (taskType === 'message' && !phone) return;
    
    loading = true;
    result = null;
    
    const datetime = new Date(`${scheduledDate}T${scheduledTime}`);
    const timestamp = Math.floor(datetime.getTime() / 1000);
    
    let res;
    if (taskType === 'message') {
      res = await ScheduleMessage(phone, message, timestamp);
    } else {
      res = await ScheduleStatus(message, timestamp);
    }
    
    loading = false;
    result = res;
    
    if (res.success) {
      phone = '';
      message = '';
      scheduledDate = '';
      scheduledTime = '';
      await loadTasks();
      setTimeout(() => result = null, 3000);
    }
  }
  
  async function handleDelete(id) {
    if (confirm('Hapus jadwal ini?')) {
      await DeleteScheduledTask(id);
      await loadTasks();
    }
  }
  
  function formatDateTime(timestamp) {
    return new Date(timestamp * 1000).toLocaleString('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  }
  
  function getMinDateTime() {
    const now = new Date();
    now.setMinutes(now.getMinutes() + 1);
    return now.toISOString().slice(0, 16);
  }
</script>

<div class="schedule-container">
  <div class="schedule-form">
    <h2>Buat Jadwal Baru</h2>
    
    <div class="form">
      <div class="form-group">
        <label>Tipe</label>
        <select bind:value={taskType}>
          <option value="message">Pesan</option>
          <option value="status">Status</option>
        </select>
      </div>
      
      {#if taskType === 'message'}
        <div class="form-group">
          <label>Nomor Telepon</label>
          <input type="text" bind:value={phone} placeholder="628123456789" />
        </div>
      {/if}
      
      <div class="form-group">
        <label>Pesan</label>
        <textarea bind:value={message} placeholder="Tulis pesan..." rows="4"></textarea>
      </div>
      
      <div class="datetime-group">
        <div class="form-group">
          <label>Tanggal</label>
          <input type="date" bind:value={scheduledDate} min={new Date().toISOString().split('T')[0]} />
        </div>
        
        <div class="form-group">
          <label>Waktu</label>
          <input type="time" bind:value={scheduledTime} />
        </div>
      </div>
      
      <button class="schedule-btn" on:click={handleSchedule} disabled={loading}>
        {loading ? 'Menjadwalkan...' : '⏰ Jadwalkan'}
      </button>
      
      {#if result}
        <div class="result {result.success ? 'success' : 'error'}">
          {result.success ? '✓ Jadwal berhasil dibuat!' : '✗ ' + result.error}
        </div>
      {/if}
    </div>
  </div>
  
  <div class="tasks-section">
    <h2>Jadwal Aktif ({tasks.length})</h2>
    
    <div class="tasks-list">
      {#if tasks.length === 0}
        <div class="empty-state">
          <div class="empty-icon">⏰</div>
          <p>Belum ada jadwal</p>
        </div>
      {:else}
        {#each tasks as task}
          <div class="task-item">
            <div class="task-header">
              <span class="task-type">{task.type === 'message' ? '✉️ Pesan' : '📢 Status'}</span>
              <span class="task-status status-{task.status}">{task.status}</span>
            </div>
            
            {#if task.recipient}
              <div class="task-recipient">Ke: {task.recipient}</div>
            {/if}
            
            <div class="task-message">{task.message}</div>
            
            <div class="task-footer">
              <div class="task-time">⏰ {formatDateTime(task.scheduledAt)}</div>
              {#if task.status === 'pending'}
                <button class="delete-btn" on:click={() => handleDelete(task.id)}>🗑️ Hapus</button>
              {/if}
            </div>
            
            {#if task.errorMsg}
              <div class="task-error">Error: {task.errorMsg}</div>
            {/if}
          </div>
        {/each}
      {/if}
    </div>
  </div>
</div>

<style>
  .schedule-container {
    display: grid;
    grid-template-columns: 400px 1fr;
    gap: 2rem;
    padding: 2rem;
    height: 100%;
    overflow: hidden;
  }

  .schedule-form, .tasks-section {
    display: flex;
    flex-direction: column;
    overflow-y: auto;
  }

  h2 {
    margin: 0 0 1.5rem 0;
    color: #e9edef;
  }

  .form {
    display: flex;
    flex-direction: column;
    gap: 1rem;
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

  input, textarea, select {
    background: #2a3942;
    border: 1px solid #374955;
    border-radius: 8px;
    padding: 0.75rem;
    color: #e9edef;
    font-size: 1rem;
    font-family: inherit;
  }

  textarea {
    resize: vertical;
  }

  input:focus, textarea:focus, select:focus {
    outline: none;
    border-color: #25d366;
  }

  .datetime-group {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1rem;
  }

  .schedule-btn {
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

  .schedule-btn:hover:not(:disabled) {
    background: #20bd5a;
    transform: translateY(-1px);
  }

  .schedule-btn:disabled {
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

  .tasks-list {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 3rem;
    color: #8696a0;
  }

  .empty-icon {
    font-size: 4rem;
    margin-bottom: 1rem;
  }

  .task-item {
    background: #202c33;
    border-radius: 12px;
    padding: 1rem;
    border: 1px solid #2a3942;
  }

  .task-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 0.75rem;
  }

  .task-type {
    font-weight: 600;
    color: #e9edef;
  }

  .task-status {
    padding: 0.25rem 0.75rem;
    border-radius: 12px;
    font-size: 0.75rem;
    font-weight: 600;
    text-transform: uppercase;
  }

  .status-pending {
    background: #ffa500;
    color: #111b21;
  }

  .status-sent {
    background: #25d366;
    color: #111b21;
  }

  .status-failed {
    background: #ff4444;
    color: white;
  }

  .task-recipient {
    color: #8696a0;
    font-size: 0.9rem;
    margin-bottom: 0.5rem;
  }

  .task-message {
    color: #e9edef;
    line-height: 1.5;
    margin-bottom: 0.75rem;
  }

  .task-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .task-time {
    color: #8696a0;
    font-size: 0.85rem;
  }

  .delete-btn {
    background: #ff4444;
    color: white;
    border: none;
    padding: 0.5rem 1rem;
    border-radius: 6px;
    font-size: 0.85rem;
    cursor: pointer;
    transition: all 0.2s;
  }

  .delete-btn:hover {
    background: #cc0000;
  }

  .task-error {
    margin-top: 0.75rem;
    padding: 0.5rem;
    background: #ff4444;
    color: white;
    border-radius: 6px;
    font-size: 0.85rem;
  }
</style>
