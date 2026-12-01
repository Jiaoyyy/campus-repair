package app

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"
)

type savedPlace struct {
	ID       int64  `json:"id"`
	Alias    string `json:"alias"`
	Location string `json:"location"`
	Version  int64  `json:"version"`
}

func (s *Server) savedPlaces(ctx context.Context, u User) ([]savedPlace, error) {
	rows, err := s.DB.QueryContext(ctx, "SELECT id,alias,location,version FROM requester_places WHERE org_id=? AND user_id=? ORDER BY id", u.OrgID, u.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	places := []savedPlace{}
	for rows.Next() {
		var place savedPlace
		if err := rows.Scan(&place.ID, &place.Alias, &place.Location, &place.Version); err != nil {
			return nil, err
		}
		places = append(places, place)
	}
	return places, rows.Err()
}

func (s *Server) managePlaces(w http.ResponseWriter, r *http.Request) {
	u := current(r)
	if u.Role != "requester" {
		s.fail(w, r, denied())
		return
	}
	if r.Method == http.MethodGet {
		places, err := s.savedPlaces(r.Context(), u)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		send(w, 200, map[string]any{"places": places})
		return
	}
	var in struct {
		Alias    string `json:"alias"`
		Location string `json:"location"`
		Version  int64  `json:"version"`
	}
	if err := decode(w, r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Alias = strings.TrimSpace(in.Alias)
	in.Location = strings.TrimSpace(in.Location)
	if r.Method != http.MethodDelete && (utf8.RuneCountInString(in.Alias) < 2 || utf8.RuneCountInString(in.Alias) > 32 || in.Location == "" || utf8.RuneCountInString(in.Location) > 200 || in.Location == in.Alias || genericDorm(in.Location)) {
		s.fail(w, r, bad("请填写 2 至 32 字的地点别称和最多 200 字的具体地址"))
		return
	}
	ctx := r.Context()
	var err error
	conflict := &Problem{409, "place_conflict", "地点已变化或别称已存在，请查看最新记录"}
	if r.Method == http.MethodPost {
		_, err = s.DB.ExecContext(ctx, "INSERT INTO requester_places(org_id,user_id,alias,location) VALUES(?,?,?,?)", u.OrgID, u.ID, in.Alias, in.Location)
	} else {
		id, e := parseID(r)
		if e != nil {
			s.fail(w, r, e)
			return
		}
		if in.Version < 1 {
			s.fail(w, r, bad("缺少地点版本"))
			return
		}
		query := "DELETE FROM requester_places WHERE id=? AND org_id=? AND user_id=? AND version=?"
		args := []any{id, u.OrgID, u.ID, in.Version}
		if r.Method == http.MethodPut {
			query = "UPDATE requester_places SET alias=?,location=?,version=version+1 WHERE id=? AND org_id=? AND user_id=? AND version=?"
			args = append([]any{in.Alias, in.Location}, args...)
		}
		result, e := s.DB.ExecContext(ctx, query, args...)
		err = e
		if err == nil {
			count, e := result.RowsAffected()
			err = e
			if err == nil && count == 0 {
				err = conflict
			}
		}
	}
	var duplicate *mysql.MySQLError
	if errors.As(err, &duplicate) && duplicate.Number == 1062 {
		err = conflict
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	send(w, 200, map[string]bool{"saved": true})
}

func genericDorm(text string) bool {
	switch text {
	case "宿舍", "寝室", "我的宿舍", "我宿舍", "我们宿舍", "我的寝室", "我寝室", "我们寝室":
		return true
	}
	return false
}

// Recognize a place only at the start of a direct report. Other locations,
// quoted speech and corrections must never be resolved by substring alone.
func placeReport(text, alias string) bool {
	text = strings.TrimSpace(text)
	for _, prefix := range []string{"帮我报修", "我要报修", "报修一下"} {
		text = strings.TrimLeft(strings.TrimPrefix(text, prefix), " ，,：:")
	}
	names := []string{alias}
	if alias == "我的宿舍" {
		names = []string{"我宿舍", "我的宿舍", "我们宿舍", "我寝室", "我的寝室", "我们寝室"}
	}
	for _, name := range names {
		rest, ok := strings.CutPrefix(text, name)
		if !ok {
			continue
		}
		rest = strings.TrimLeft(rest, "里的 ，,：:")
		// Only resolve straightforward descriptions of a fault at the named place.
		// Unrecognized or compound references fall back to the normal draft flow.
		if placeSymptom.MatchString(rest) {
			return true
		}
	}
	return false
}

func exactPlaceReply(text string, places []savedPlace) *savedPlace {
	reply := strings.Trim(strings.TrimSpace(text), "。！")
	reply = strings.TrimPrefix(reply, "就在")
	reply = strings.TrimPrefix(reply, "在")
	var match *savedPlace
	for i := range places {
		if reply == places[i].Alias || (places[i].Alias == "我的宿舍" && genericDorm(reply) && reply != "宿舍" && reply != "寝室") {
			if match != nil {
				return nil
			}
			match = &places[i]
		}
	}
	return match
}

func reportedPlace(text string, places []savedPlace) *savedPlace {
	var match *savedPlace
	for i := range places {
		if placeReport(text, places[i].Alias) || (places[i].Alias == "我的宿舍" && implicitDormReport(text)) {
			if match != nil {
				return nil
			}
			match = &places[i]
		}
	}
	return match
}

// Implicit ownership applies only to a direct fault report, never when learning an address.
func implicitDormReport(text string) bool {
	return placeReport(text, "宿舍") || placeReport(text, "寝室")
}

func implicitDormContext(previous *RepairDraft, history []chatMessage) bool {
	if previous != nil {
		return false
	}
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role == "user" {
			return !containsAny(history[i].Content, "同学", "朋友", "别人", "代报", "隔壁", "公共", "走廊", "楼道")
		}
	}
	return true
}

const placeFault = "(?:漏水|渗水|积水|坏了|不亮|不制冷|不制热|不出热水|没热水|不通电|没电|停电|断电|跳闸|没反应|闪烁|打不开|断网|冒烟|漏电|松动)"

var possiblePlaceReport = regexp.MustCompile(placeFault)
var placeSymptom = regexp.MustCompile(`^(?:的)?(?:水龙头|洗手池|卫生间|厕所|水管|热水器|淋浴器|花洒|洗衣机|空调|灯具|灯|插座|门锁|窗户|网络|天花板)?(?:下面|上面|里面|一直|又|在|开始|突然|有点|好像)*` + placeFault + `(?:了|严重|怎么办|咋办|帮我报修|请帮我报修|[，,。！!？? ])*$`)

// Ground the editable draft in the user's current statement if the model omitted
// the address. Saving it as a preference remains a separate user action.
var statedDorm = regexp.MustCompile(`(?:^|[，。！,;； ])(?:我(?:们)?(?:现在|目前|已经|刚)?(?:住在?|搬到|搬进)|我(?:们)?的?(?:宿舍|寝室)(?:位于|地址是|在|是)?)[：: ]*([\p{Han}A-Za-z0-9· -]{0,30}?(?:号楼|栋|幢|楼|公寓|舍|座)[ -]*[A-Za-z]?[0-9]{2,5}[A-Za-z]?(?:室|房间)?)(?:$|[，。！,;； ])`)

func declaredDormLocation(text string) string {
	if containsAny(text, "同学", "朋友", "别人", "代报", "之前", "以前", "原来", "不是", "不住", "如果", "假如", "比如", "例如", "隔壁", "旁边", "“", "或", "帮人") {
		return ""
	}
	matches := statedDorm.FindAllStringSubmatch(text, 2)
	if len(matches) != 1 {
		return ""
	}
	return strings.TrimSpace(matches[0][1])
}

// Return a suggestion only from a submitted draft paired with the owner's
// own dorm report. Ordinary work-order addresses do not establish residence.
func (s *Server) suggestDorm(w http.ResponseWriter, r *http.Request) {
	u := current(r)
	if u.Role != "requester" {
		s.fail(w, r, denied())
		return
	}
	rows, err := s.DB.QueryContext(r.Context(), `SELECT d.location, COALESCE((
  SELECT m.content FROM messages m WHERE m.conversation_id=c.id
  AND m.role='user' AND m.status='complete' AND m.id<d.message_id
  ORDER BY m.id DESC LIMIT 1),'')
  FROM repair_drafts d JOIN conversations c ON c.id=d.conversation_id
  WHERE c.org_id=? AND c.owner_id=? AND d.status='submitted' AND d.location<>''
  ORDER BY d.order_id DESC LIMIT 32`, u.OrgID, u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var location, question string
		if err := rows.Scan(&location, &question); err != nil {
			s.fail(w, r, err)
			return
		}
		if placeReport(question, "我的宿舍") && !genericDorm(location) {
			send(w, 200, map[string]string{"location": location})
			return
		}
	}
	if err := rows.Err(); err != nil {
		s.fail(w, r, err)
		return
	}
	send(w, 200, map[string]string{"location": ""})
}
