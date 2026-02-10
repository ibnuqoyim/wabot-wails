package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
	"wabot-wails/ai"
	"wabot-wails/scheduler"
	"wabot-wails/whatsapp"

	"go.mau.fi/whatsmeow/types/events"
)

// App struct
type App struct {
	ctx           context.Context
	waClient      *whatsapp.WAClient
	messageStore  *whatsapp.MessageStore
	scheduler     *scheduler.Scheduler
	aiConfig      *ai.AIConfig
	aiClient      ai.AIProvider
	knowledgeBase *ai.KnowledgeBase
	contactDB     *sql.DB
}

// NewApp creates a new App application struct
func NewApp() *App {
	// Initialize message store with database
	messageStore, err := whatsapp.NewMessageStore("wabot.db")
	if err != nil {
		log.Printf("Failed to initialize message store: %v", err)
		// Fallback to empty store
		messageStore = &whatsapp.MessageStore{}
	}

	// Initialize knowledge base with database
	knowledgeBase, err := ai.NewKnowledgeBase("wabot.db")
	if err != nil {
		log.Printf("Failed to initialize knowledge base: %v", err)
		knowledgeBase = nil
	}

	// Open database for contact personalization
	contactDB, err := sql.Open("sqlite3", "wabot.db")
	if err != nil {
		log.Printf("Failed to open contact DB: %v", err)
		contactDB = nil
	} else {
		// Initialize contact personalization table
		if err := whatsapp.InitContactPersonalizationDB(contactDB); err != nil {
			log.Printf("Failed to initialize contact personalization: %v", err)
		}
	}

	return &App{
		messageStore:  messageStore,
		knowledgeBase: knowledgeBase,
		contactDB:     contactDB,
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Initialize WhatsApp client
	client, err := whatsapp.NewWAClient("wabot.db")
	if err != nil {
		log.Printf("Failed to create WhatsApp client: %v", err)
		return
	}

	a.waClient = client

	// Auto-reconnect if session exists
	if client.HasSession() {
		log.Println("Existing session found, attempting to reconnect...")
		err = client.Connect()
		if err != nil {
			log.Printf("Failed to reconnect: %v", err)
		} else {
			log.Println("Successfully reconnected to WhatsApp")
		}
	}

	// Initialize AI config
	aiConfig, err := ai.LoadConfig()
	if err != nil {
		log.Printf("Failed to load AI config: %v", err)
	} else {
		a.aiConfig = aiConfig
		if aiConfig.Enabled {
			a.aiClient = ai.GetProvider(aiConfig)
			log.Printf("AI auto-reply enabled with provider: %s", aiConfig.Provider)
		}
	}

	// Set event handler for incoming messages
	a.waClient.SetEventHandler(func(evt *events.Message) {
		// Skip group messages (status updates from other people)
		if evt.Info.IsGroup {
			log.Printf("Skipping group message from %s in group %s", evt.Info.Sender, evt.Info.Chat)
			return
		}

		msg := whatsapp.ParseMessage(evt)
		log.Printf("New message from %s (%s): %s [Type: %s]", msg.FromName, msg.From, msg.Text, msg.Type)

		// Save message to store
		a.messageStore.AddMessage(msg)

		// Check if AI auto-reply is enabled and message is from whitelisted number
		if a.aiConfig != nil && a.aiConfig.Enabled && msg.Type == "text" {
			log.Printf("Checking whitelist for: %s", msg.PhoneNumber)

			if a.aiConfig.IsWhitelisted(msg.PhoneNumber) {
				log.Printf("✓ Number %s is whitelisted", msg.PhoneNumber)
				log.Printf("✓ Message type is text, sending to AI...")
				go a.sendAIReply(msg)
			} else {
				log.Printf("✗ Number %s is not whitelisted", msg.PhoneNumber)
			}
		} else {
			log.Printf("AI auto-reply disabled: Config=%v, Enabled=%v, Client=%v",
				a.aiConfig != nil,
				a.aiConfig != nil && a.aiConfig.Enabled,
				a.aiClient != nil)
		}
	})

	// Initialize scheduler
	sched, err := scheduler.NewScheduler("wabot.db", a.waClient)
	if err != nil {
		log.Printf("Failed to create scheduler: %v", err)
		return
	}
	a.scheduler = sched
	a.scheduler.Start()
	log.Println("Scheduler initialized and started")
}

// shutdown is called when the app is closing
func (a *App) shutdown(ctx context.Context) {
	if a.scheduler != nil {
		a.scheduler.Stop()
	}
	if a.waClient != nil {
		a.waClient.Disconnect()
	}
}

// GetConnectionStatus returns the current WhatsApp connection status
func (a *App) GetConnectionStatus() string {
	if a.waClient == nil {
		return "disconnected"
	}

	if a.waClient.IsConnected() {
		return "connected"
	}

	// Check if session exists but not connected yet
	if a.waClient.HasSession() {
		return "reconnecting"
	}

	return "disconnected"
}

// Login initiates WhatsApp login and returns QR code
func (a *App) Login() map[string]interface{} {
	if a.waClient == nil {
		return map[string]interface{}{
			"success": false,
			"error":   "WhatsApp client not initialized",
		}
	}

	// Connect to WhatsApp
	err := a.waClient.Connect()
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to connect: %v", err),
		}
	}

	// Get QR code
	qrCode, err := a.waClient.GetQRCode()
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to get QR code: %v", err),
		}
	}

	// If qrCode is empty, it means login was successful (existing session)
	if qrCode == "" {
		return map[string]interface{}{
			"success":   true,
			"qrCode":    "",
			"connected": true,
		}
	}

	return map[string]interface{}{
		"success": true,
		"qrCode":  qrCode,
	}
}

// Logout disconnects and removes WhatsApp session
func (a *App) Logout() map[string]interface{} {
	if a.waClient == nil {
		return map[string]interface{}{
			"success": false,
			"error":   "WhatsApp client not initialized",
		}
	}

	err := a.waClient.Logout()
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to logout: %v", err),
		}
	}

	// Clear messages
	a.messageStore.Clear()

	return map[string]interface{}{
		"success": true,
	}
}

// GetMessages returns all received messages
func (a *App) GetMessages() []whatsapp.Message {
	return a.messageStore.GetMessages()
}

// SendMessage sends a message to a contact
func (a *App) SendMessage(phone, message string) map[string]interface{} {
	if a.waClient == nil || !a.waClient.IsConnected() {
		return map[string]interface{}{
			"success": false,
			"error":   "Not connected to WhatsApp",
		}
	}

	// Parse JID
	jid, err := whatsapp.ParseJID(phone)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Invalid phone number: %v", err),
		}
	}

	// Send message
	err = a.waClient.SendMessage(jid, message)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to send message: %v", err),
		}
	}

	log.Printf("Message sent to %s", phone)

	// Save sent message to database so it appears in message view
	// Use NormalizeJID to ensure it groups with messages from same user
	sentMsg := whatsapp.Message{
		ID:          fmt.Sprintf("sent-%d", time.Now().UnixNano()),
		From:        whatsapp.NormalizeJID(jid.String()),
		PhoneNumber: whatsapp.ExtractPhoneFromJID(jid.String()), // Extract phone for grouping
		FromName:    phone,
		Text:        message,
		Type:        "text",
		Timestamp:   time.Now().Unix(),
		IsFromMe:    true, // Sent by us (bot)
	}
	a.messageStore.AddMessage(sentMsg)
	log.Printf("💾 Sent message saved to message store")

	return map[string]interface{}{
		"success": true,
	}
}

// SendStatus posts a WhatsApp status
func (a *App) SendStatus(message string) map[string]interface{} {
	if a.waClient == nil || !a.waClient.IsConnected() {
		return map[string]interface{}{
			"success": false,
			"error":   "Not connected to WhatsApp",
		}
	}

	err := a.waClient.SendStatus(message)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to send status: %v", err),
		}
	}

	log.Println("Status posted successfully")
	return map[string]interface{}{
		"success": true,
	}
}

// GetContacts returns list of contacts
func (a *App) GetContacts() []whatsapp.Contact {
	if a.waClient == nil || !a.waClient.IsConnected() {
		return []whatsapp.Contact{}
	}

	contacts, err := a.waClient.GetContacts()
	if err != nil {
		log.Printf("Failed to get contacts: %v", err)
		return []whatsapp.Contact{}
	}

	return contacts
}

// ScheduleMessage schedules a message to be sent later
func (a *App) ScheduleMessage(phone, message string, scheduledAt int64) map[string]interface{} {
	if a.scheduler == nil {
		return map[string]interface{}{
			"success": false,
			"error":   "Scheduler not initialized",
		}
	}

	task := scheduler.ScheduledTask{
		Type:        "message",
		Recipient:   phone,
		Message:     message,
		ScheduledAt: scheduledAt,
	}

	id, err := a.scheduler.AddTask(task)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to schedule message: %v", err),
		}
	}

	log.Printf("Message scheduled: ID=%d", id)
	return map[string]interface{}{
		"success": true,
		"id":      id,
	}
}

// ScheduleStatus schedules a status to be posted later
func (a *App) ScheduleStatus(message string, scheduledAt int64) map[string]interface{} {
	if a.scheduler == nil {
		return map[string]interface{}{
			"success": false,
			"error":   "Scheduler not initialized",
		}
	}

	task := scheduler.ScheduledTask{
		Type:        "status",
		Message:     message,
		ScheduledAt: scheduledAt,
	}

	id, err := a.scheduler.AddTask(task)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to schedule status: %v", err),
		}
	}

	log.Printf("Status scheduled: ID=%d", id)
	return map[string]interface{}{
		"success": true,
		"id":      id,
	}
}

// GetScheduledTasks returns all scheduled tasks
func (a *App) GetScheduledTasks() []scheduler.ScheduledTask {
	if a.scheduler == nil {
		return []scheduler.ScheduledTask{}
	}

	tasks, err := a.scheduler.GetTasks()
	if err != nil {
		log.Printf("Failed to get scheduled tasks: %v", err)
		return []scheduler.ScheduledTask{}
	}

	return tasks
}

// DeleteScheduledTask deletes a scheduled task
func (a *App) DeleteScheduledTask(id int64) map[string]interface{} {
	if a.scheduler == nil {
		return map[string]interface{}{
			"success": false,
			"error":   "Scheduler not initialized",
		}
	}

	err := a.scheduler.DeleteTask(id)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to delete task: %v", err),
		}
	}

	log.Printf("Scheduled task deleted: ID=%d", id)
	return map[string]interface{}{
		"success": true,
	}
}

// ============= AI Methods =============

// GetAIConfig returns the current AI configuration
func (a *App) GetAIConfig() *ai.AIConfig {
	if a.aiConfig == nil {
		config, _ := ai.LoadConfig()
		a.aiConfig = config
	}
	return a.aiConfig
}

// UpdateAIConfig updates the AI configuration
func (a *App) UpdateAIConfig(config ai.AIConfig) map[string]interface{} {
	if err := config.Save(); err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to save config: %v", err),
		}
	}

	a.aiConfig = &config

	// Reinitialize AI client if enabled
	if config.Enabled {
		a.aiClient = ai.GetProvider(&config)
		log.Printf("AI auto-reply enabled with provider: %s", config.Provider)
	} else {
		a.aiClient = nil
		log.Println("AI auto-reply disabled")
	}

	return map[string]interface{}{
		"success": true,
	}
}

// GetOllamaModels returns list of available Ollama models
func (a *App) GetOllamaModels(url string) []string {
	client := ai.NewOllamaClient(url, "")
	models, err := client.ListModels()
	if err != nil {
		log.Printf("Failed to get Ollama models: %v", err)
		return []string{}
	}
	return models
}

// TestOllamaConnection tests connection to Ollama
func (a *App) TestOllamaConnection(url string) map[string]interface{} {
	client := ai.NewOllamaClient(url, "")
	if err := client.TestConnection(); err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Connection failed: %v", err),
		}
	}

	return map[string]interface{}{
		"success": true,
		"message": "Connected successfully",
	}
}

// sendAIReply sends an AI-generated reply to a message
func (a *App) sendAIReply(msg whatsapp.Message) {
	if a.aiClient == nil {
		log.Printf("✗ AI client is nil, cannot send reply")
		return
	}

	log.Printf("🤖 Generating AI reply for message from %s: '%s'", msg.FromName, msg.Text)

	// Use system prompt from config
	systemPrompt := ""
	if a.aiConfig != nil {
		systemPrompt = a.aiConfig.SystemPrompt
	}

	// Get contact info for personalization
	if a.contactDB != nil {
		personalization, err := whatsapp.GetContactPersonalization(a.contactDB, msg.From)
		if err == nil && personalization != nil && personalization.Notes != "" {
			// Prepend contact notes to system prompt for personalization
			personalizedPrompt := fmt.Sprintf("Context about this contact:\n%s\n\n%s", personalization.Notes, systemPrompt)
			systemPrompt = personalizedPrompt
			log.Printf("📝 Using personalized context for %s", msg.FromName)
		}
	}

	// Get relevant context from knowledge base
	userPrompt := msg.Text
	if a.knowledgeBase != nil {
		context := a.knowledgeBase.FindRelevantContext(msg.Text)
		if context != "" {
			log.Printf("📚 Found relevant knowledge context")
			// Prepend context to user message
			userPrompt = "Context:\n" + context + "\n\nUser question: " + msg.Text
		}
	}

	response, err := a.aiClient.GenerateWithSystem(systemPrompt, userPrompt)
	if err != nil {
		log.Printf("✗ Failed to generate AI response: %v", err)
		return
	}

	log.Printf("✓ AI response generated: '%s'", response)

	// Send reply
	jid, err := whatsapp.ParseJID(msg.From)
	if err != nil {
		log.Printf("✗ Failed to parse JID: %v", err)
		return
	}

	log.Printf("📤 Sending AI reply to %s...", msg.From)
	err = a.waClient.SendMessage(jid, response)
	if err != nil {
		log.Printf("✗ Failed to send AI reply: %v", err)
		return
	}

	log.Printf("✅ AI reply sent successfully to %s", msg.FromName)

	// Save AI reply to message store so it appears in frontend
	// Use the recipient's JID as "From" so it shows as outgoing message (from me)
	aiReplyMsg := whatsapp.Message{
		ID:          msg.ID + "_ai_reply",
		From:        msg.From,
		PhoneNumber: msg.PhoneNumber, // Use same phone number for grouping
		FromName:    msg.FromName,
		Text:        response,
		Type:        "text",
		Timestamp:   msg.Timestamp + 1, // Slightly after user message
		IsGroup:     false,
		IsFromMe:    true,
	}
	a.messageStore.AddMessage(aiReplyMsg)
	log.Printf("💾 AI reply saved to message store")
}

// ============================================================================
// Knowledge Management Methods
// ============================================================================

// GetKnowledgeFiles returns all knowledge files
func (a *App) GetKnowledgeFiles() ([]ai.FileWithKeywords, error) {
	if a.knowledgeBase == nil {
		return nil, fmt.Errorf("knowledge base not initialized")
	}
	return ai.GetAllFilesWithKeywords(a.knowledgeBase.GetDB())
}

// SaveKnowledgeFile saves a new knowledge file
func (a *App) SaveKnowledgeFile(name, content string) error {
	if a.knowledgeBase == nil {
		return fmt.Errorf("knowledge base not initialized")
	}

	file := &ai.KnowledgeFile{
		Name:    name,
		Content: content,
	}

	return ai.SaveKnowledgeFile(a.knowledgeBase.GetDB(), file)
}

// UpdateKnowledgeFile updates an existing knowledge file
func (a *App) UpdateKnowledgeFile(id int, name, content string) error {
	if a.knowledgeBase == nil {
		return fmt.Errorf("knowledge base not initialized")
	}

	file := &ai.KnowledgeFile{
		ID:      id,
		Name:    name,
		Content: content,
	}

	return ai.SaveKnowledgeFile(a.knowledgeBase.GetDB(), file)
}

// DeleteKnowledgeFile deletes a knowledge file
func (a *App) DeleteKnowledgeFile(id int) error {
	if a.knowledgeBase == nil {
		return fmt.Errorf("knowledge base not initialized")
	}
	return ai.DeleteKnowledgeFile(a.knowledgeBase.GetDB(), id)
}

// GetKeywords returns all keywords with file counts
func (a *App) GetKeywords() ([]ai.KeywordWithFiles, error) {
	if a.knowledgeBase == nil {
		return nil, fmt.Errorf("knowledge base not initialized")
	}
	keywords, err := ai.GetAllKeywordsWithFileCount(a.knowledgeBase.GetDB())
	log.Printf("GetKeywords called, returned %d keywords, error: %v", len(keywords), err)
	if len(keywords) > 0 {
		log.Printf("First keyword: %+v", keywords[0])
	}
	return keywords, err
}

// SaveKeyword saves a new keyword
func (a *App) SaveKeyword(keyword string) (int, error) {
	if a.knowledgeBase == nil {
		return 0, fmt.Errorf("knowledge base not initialized")
	}
	return ai.SaveKeyword(a.knowledgeBase.GetDB(), keyword)
}

// DeleteKeyword deletes a keyword
func (a *App) DeleteKeyword(id int) error {
	if a.knowledgeBase == nil {
		return fmt.Errorf("knowledge base not initialized")
	}
	return ai.DeleteKeyword(a.knowledgeBase.GetDB(), id)
}

// LinkKeywordToFile links a keyword to a file
func (a *App) LinkKeywordToFile(keywordID, fileID int) error {
	if a.knowledgeBase == nil {
		return fmt.Errorf("knowledge base not initialized")
	}
	return ai.LinkKeywordToFile(a.knowledgeBase.GetDB(), keywordID, fileID)
}

// UnlinkKeywordFromFile unlinks a keyword from a file
func (a *App) UnlinkKeywordFromFile(keywordID, fileID int) error {
	if a.knowledgeBase == nil {
		return fmt.Errorf("knowledge base not initialized")
	}
	return ai.UnlinkKeywordFromFile(a.knowledgeBase.GetDB(), keywordID, fileID)
}

// GetKeywordsForFile returns all keywords for a file
func (a *App) GetKeywordsForFile(fileID int) ([]ai.Keyword, error) {
	if a.knowledgeBase == nil {
		return nil, fmt.Errorf("knowledge base not initialized")
	}
	return ai.GetKeywordsForFile(a.knowledgeBase.GetDB(), fileID)
}

// GetFilesForKeyword returns all files for a keyword ID
func (a *App) GetFilesForKeywordID(keywordID int) ([]ai.KnowledgeFile, error) {
	fmt.Println("GetFilesForKeywordID", keywordID)
	if a.knowledgeBase == nil {
		return nil, fmt.Errorf("knowledge base not initialized")
	}

	// Get keyword first
	keywords, err := ai.GetAllKeywords(a.knowledgeBase.GetDB())
	if err != nil {
		return nil, err
	}

	for _, kw := range keywords {
		if kw.ID == keywordID {
			return ai.GetFilesForKeyword(a.knowledgeBase.GetDB(), kw.Keyword)
		}
	}

	return []ai.KnowledgeFile{}, nil
}

// ============================================================================
// Contact Management Methods
// ============================================================================

// GetContactInfoList returns all contacts from whatsmeow with personalization
func (a *App) GetContactInfoList() ([]whatsapp.ContactWithPersonalization, error) {
	if a.contactDB == nil {
		return nil, fmt.Errorf("contact database not initialized")
	}
	return whatsapp.GetAllContactsWithPersonalization(a.contactDB)
}

// SaveContactPersonalization saves personalization notes for a contact
func (a *App) SaveContactPersonalization(jid, notes string) error {
	if a.contactDB == nil {
		return fmt.Errorf("contact database not initialized")
	}
	return whatsapp.SaveContactPersonalization(a.contactDB, jid, notes)
}

// GetContactPersonalization retrieves personalization for a contact
func (a *App) GetContactPersonalization(jid string) (*whatsapp.ContactPersonalization, error) {
	if a.contactDB == nil {
		return nil, fmt.Errorf("contact database not initialized")
	}
	return whatsapp.GetContactPersonalization(a.contactDB, jid)
}

// DeleteContactPersonalization deletes personalization for a contact
func (a *App) DeleteContactPersonalization(jid string) error {
	if a.contactDB == nil {
		return fmt.Errorf("contact database not initialized")
	}
	return whatsapp.DeleteContactPersonalization(a.contactDB, jid)
}

// DeleteMessage deletes a single message
func (a *App) DeleteMessage(id string) error {
	if a.messageStore == nil {
		return fmt.Errorf("message store not initialized")
	}
	return whatsapp.DeleteMessage(a.messageStore.GetDB(), id)
}

// DeleteAllMessages deletes all messages
func (a *App) DeleteAllMessages() error {
	if a.messageStore == nil {
		return fmt.Errorf("message store not initialized")
	}
	err := whatsapp.DeleteAllMessages(a.messageStore.GetDB())
	if err == nil {
		// Clear in-memory messages too
		a.messageStore.ClearMessages()
	}
	return err
}
