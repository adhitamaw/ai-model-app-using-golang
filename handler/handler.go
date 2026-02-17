package handler

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strings"

	"github.com/ai-model-app/model"
	"github.com/ai-model-app/model/dto"
	"github.com/ai-model-app/service"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	MaskModel(c *gin.Context)
	TranslateModel(c *gin.Context)
	ChatModel(c *gin.Context)
}

type handler struct {
	t       *template.Template
	service service.Service
}

func (h *handler) ChatModel(c *gin.Context) {
	data := model.Payload{
		Inputs: c.Query("message"),
	}

	template := "chat.html"

	if data.Inputs == "" {
		h.t.ExecuteTemplate(c.Writer, template, gin.H{
			"Data": nil,
			"Err":  "message cannot be empty",
		})
		return
	}

	prompt := data.Inputs + ", jelasin dalam bahasa indonesia"

	routerModels := []string{
		"Qwen/Qwen2.5-7B-Instruct:fastest",
	}

	for _, modelName := range routerModels {
		println("Trying router chat model:", modelName)
		respBody, err := h.service.RequestHuggingfaceChat(prompt, modelName)
		if err != nil {
			println("Router model", modelName, "failed with error:", err.Error())
			continue
		}

		var chatResp dto.ChatCompletionResponse
		if json.Unmarshal(respBody, &chatResp) == nil && len(chatResp.Choices) > 0 {
			content := sanitizeChatText(chatResp.Choices[0].Message.Content)
			if content != "" {
				h.t.ExecuteTemplate(c.Writer, template, gin.H{
					"Data": []dto.Chat{{GeneratedText: content}},
					"Err":  nil,
				})
				return
			}
		}

		var responseError dto.Error
		if json.Unmarshal(respBody, &responseError) == nil && responseError.Error != "" {
			println("Router model", modelName, "response error:", responseError.Error)
		}
	}

	hfInferenceModels := []string{
		"google/flan-t5-base",
		"HuggingFaceH4/zephyr-7b-beta",
		"tiiuae/falcon-7b-instruct",
	}

	for _, modelName := range hfInferenceModels {
		println("Trying hf-inference chat fallback model:", modelName)
		fallbackPayload := model.Payload{Inputs: prompt}
		respBody, err := h.service.RequestHuggingface(fallbackPayload, modelName)
		if err != nil {
			println("Fallback model", modelName, "failed with error:", err.Error())
			continue
		}

		var responseJSON []dto.Chat
		if json.Unmarshal(respBody, &responseJSON) == nil && len(responseJSON) > 0 {
			for i := range responseJSON {
				responseJSON[i].GeneratedText = sanitizeChatText(responseJSON[i].GeneratedText)
			}
			h.t.ExecuteTemplate(c.Writer, template, gin.H{
				"Data": responseJSON,
				"Err":  nil,
			})
			return
		}

		var responseError dto.Error
		if json.Unmarshal(respBody, &responseError) == nil && responseError.Error != "" {
			println("Fallback model", modelName, "response error:", responseError.Error)
		}
	}

	h.t.ExecuteTemplate(c.Writer, template, gin.H{
		"Data": nil,
		"Err":  "All chat models are unavailable. Please check HF token permission for Inference Providers and model availability.",
	})
}

func sanitizeChatText(text string) string {
	cleanText := strings.TrimSpace(text)
	cleanText = strings.TrimLeft(cleanText, "\u200B\u200C\u200D\uFEFF")
	return strings.TrimSpace(cleanText)
}

func (h *handler) TranslateModel(c *gin.Context) {
	data := model.Payload{
		Inputs: c.Query("message"),
	}

	template := "translate.html"

	if data.Inputs == "" {
		h.t.ExecuteTemplate(c.Writer, template, gin.H{
			"Data": nil,
			"Err":  "message cannot be empty",
		})
		return
	}

	respBody, err := h.service.RequestHuggingface(data, "Helsinki-NLP/opus-mt-id-en")
	if err != nil {
		h.t.ExecuteTemplate(c.Writer, template, gin.H{
			"Data": nil,
			"Err":  err.Error(),
		})
		return
	}

	var responseJSON []dto.Translation
	err = json.Unmarshal(respBody, &responseJSON)
	if err != nil {
		var responseError dto.Error
		err = json.Unmarshal(respBody, &responseError)
		if err != nil {
			h.t.ExecuteTemplate(c.Writer, template, gin.H{
				"Data": nil,
				"Err":  err.Error(),
			})
			return
		}
		h.t.ExecuteTemplate(c.Writer, template, gin.H{
			"Data": nil,
			"Err":  responseError.Error,
		})
		return
	}

	h.t.ExecuteTemplate(c.Writer, template, gin.H{
		"Data": responseJSON,
		"Err":  nil,
	})
}

func (h *handler) MaskModel(c *gin.Context) {
	data := model.Payload{}
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	respBody, err := h.service.RequestHuggingface(data, "bert-base-uncased")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var responseJSON []map[string]interface{}
	err = json.Unmarshal(respBody, &responseJSON)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, responseJSON)
}

func NewHandler(t *template.Template, service service.Service) Handler {
	return &handler{
		t:       t,
		service: service,
	}
}
