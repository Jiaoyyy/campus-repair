package app

import (
	"context"
	"strings"
)

// This policy controls data access only. The model handles normal conversation;
// an empty search result is context for a reply, never a substitute for one.
type assistantKnowledge struct {
	Hits                []Evidence
	Mode, State, Notice string
}

func containsAny(text string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(text, term) {
			return true
		}
	}
	return false
}
func knowledgeQuestion(text string) bool {
	return repairCategory(text) != "" || containsAny(text, "报修", "维修", "故障", "宿舍", "楼栋", "灯", "电器", "照明", "水管", "漏水", "漏电", "冒烟", "插座", "安全", "校方", "学校", "规定", "须知", "制度", "时限", "资料", "流程", "给排水", "电路", "带电操作", "带电维修")
}
func evidenceQuestion(text string) bool {
	return containsAny(text, "规定", "制度", "校方", "学校", "时限", "多久", "几天", "几小时", "安全", "需要", "要求", "流程", "根据资料")
}
func lastUserInput(history []chatMessage) string {
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role == "user" {
			return history[i].Content
		}
	}
	return ""
}
func knowledgeQuery(input string, history []chatMessage) string {
	previous := lastUserInput(history)
	// Keep explicit greetings/thanks independent of a previous repair topic.
	if containsAny(input, "你好", "谢谢", "再见", "你是谁", "你能做什么", "你有什么功能") && !knowledgeQuestion(input) {
		return ""
	}
	query := input
	if !knowledgeQuestion(input) {
		if !knowledgeQuestion(previous) {
			return ""
		}
		query = previous + " " + input
	}
	chars := []rune(strings.TrimSpace(query))
	if len(chars) > 500 {
		chars = chars[:500]
	}
	return string(chars)
}
func (s *Server) assistantKnowledge(ctx context.Context, u User, agentID int64, input string, history []chatMessage) assistantKnowledge {
	result := assistantKnowledge{Hits: []Evidence{}, Mode: "none", State: "not_requested"}
	query := knowledgeQuery(input, history)
	if query == "" {
		return result
	}
	return s.searchAssistantKnowledge(ctx, u, agentID, query, 4)
}

func (s *Server) searchAssistantKnowledge(ctx context.Context, u User, agentID int64, query string, limit int) assistantKnowledge {
	result := assistantKnowledge{Hits: []Evidence{}, Mode: "keyword", State: "empty"}
	// No bound published material means there is no evidence to search. Do not
	// make an embedding call or depend on Qdrant just to continue a conversation.
	scope, args := knowledgeScope(u, agentID)
	var count int
	if err := s.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM knowledge_materials m WHERE "+scope+" AND m.published_generation>0", args...).Scan(&count); err != nil {
		result.State = "unavailable"
		result.Notice = "资料查询暂不可用；本轮可以继续梳理问题，但未核实校方规定和维修时限。"
		return result
	}
	if count == 0 {
		result.State = "empty"
		return result
	}
	if vectorConfig().configured() {
		result.Mode = "hybrid"
	}
	hits, err := s.searchKnowledgeLimit(ctx, u, agentID, query, result.Mode, limit)
	if err != nil && result.Mode == "hybrid" {
		hits, err = s.searchKnowledgeLimit(ctx, u, agentID, query, "keyword", limit)
		result.Mode = "keyword"
		result.Notice = "部分资料检索暂不可用，本轮已使用可用的文字资料。"
	}
	if err != nil {
		result.State = "unavailable"
		result.Notice = "资料查询暂不可用；本轮可以继续梳理问题，但未核实校方规定和维修时限。"
		return result
	}
	for i := range hits {
		hits[i] = focusPassage(hits[i], query)
	}
	result.Hits = removeContainedPassages(hits)
	result.State = "empty"
	if len(hits) > 0 {
		result.State = "found"
	}
	if result.Notice != "" {
		result.State = "degraded"
	}
	return result
}
func assistantContextNote(role, input string, history []chatMessage, knowledge assistantKnowledge) string {
	note := map[string]string{
		"not_requested": "本轮无需查询资料。正常回应用户，不要无故提及缺少资料。",
		"empty":         "本轮已查询授权资料但没有相关命中。仍应正常交流、解释通用报修操作或追问故障信息；只有涉及校方事实时说明无法确认，禁止伪造出处。",
		"found":         "本轮有授权资料。使用或转述片段的事实、安全提醒或报修要求时，必须在对应句末输出该片段的 citation 标记；不能只复述内容却省略来源。未使用的片段不能引用，追问和普通交流不必强行引用。",
		"degraded":      "部分检索能力不可用，已回退到可用文字资料。只使用实际提供的片段，不能宣称完整资料均已核实。",
		"unavailable":   "本轮资料查询失败。明确说明资料暂不可用，仍可继续交流、追问位置和现象；禁止将失败描述为未找到制度或虚构校方事实。",
	}[knowledge.State]
	if len(knowledge.Hits) > 0 {
		note += " 回答资料问题时，先用自己的话直接回答，再从证据中提炼与本题有关的细节，按用户需要用简短段落或步骤组织。处置类问题优先说现在该怎么做，再说明必要的提醒或联系对象。用户只问当下处置时，到处置建议即可，无需补充事后报修或附件流程。每条依据同一资料的结论后标注对应 citation。只写材料支持的细节，省略无关内容。"
	}
	note += " 当前报修类别：" + categoryLabels() + "。回答当前可选类别时以此目录为准；旧材料中的类别举例不限定当前范围。报修人可在普通建单或助手草稿卡中选择照片和短视频，由本人确认提交；助手无法查看附件内容。"
	if role == "admin" && dispatchQuestion(input) && repairCategory(input) == "" {
		note += " 用户在询问维修人员，但未指定故障类别；可按上述类别查询。请自然询问想了解哪一类，不要猜测总人数或人员负载。"
	}
	return note
}
