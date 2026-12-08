package app

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"strings"
	"time"
)

//go:embed schema.sql
var schema string

func Initialize(db *sql.DB, c Config) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// Keep concurrent API startups from installing the same one-time migration.
	lock, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer lock.Close()
	var acquired int
	if err = lock.QueryRowContext(ctx, "SELECT GET_LOCK(CONCAT(DATABASE(), ':initialize'),10)").Scan(&acquired); err != nil {
		return err
	}
	if acquired != 1 {
		return fmt.Errorf("schema initialization lock unavailable")
	}
	defer func() {
		releaseCtx, stop := context.WithTimeout(context.Background(), time.Second)
		defer stop()
		_, _ = lock.ExecContext(releaseCtx, "DO RELEASE_LOCK(CONCAT(DATABASE(), ':initialize'))")
	}()
	for _, statement := range strings.Split(schema, ";") {
		if strings.TrimSpace(statement) != "" {
			if _, err := db.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("schema initialization failed: %w", err)
			}
		}
	}
	if _, err := db.ExecContext(ctx, "INSERT IGNORE INTO schema_migrations VALUES(1,UTC_TIMESTAMP(6)),(2,UTC_TIMESTAMP(6)),(3,UTC_TIMESTAMP(6)),(4,UTC_TIMESTAMP(6)),(5,UTC_TIMESTAMP(6)),(7,UTC_TIMESTAMP(6)),(11,UTC_TIMESTAMP(6))"); err != nil {
		return err
	}
	var visitColumn int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='work_order_visit_context' AND column_name='revisit_required'").Scan(&visitColumn); err != nil {
		return err
	}
	if visitColumn == 0 {
		if _, err := db.ExecContext(ctx, "ALTER TABLE work_order_visit_context ADD COLUMN revisit_required BOOLEAN NOT NULL DEFAULT FALSE"); err != nil {
			return err
		}
	}
	if _, err := db.ExecContext(ctx, "INSERT IGNORE INTO schema_migrations VALUES(8,UTC_TIMESTAMP(6))"); err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "INSERT IGNORE INTO organizations VALUES(1,'演示校区'),(2,'隔离测试组织')"); err != nil {
		return err
	}
	seeds := []struct {
		Username, Name, Role, Password string
		Org                            int64
	}{
		{"admin", "后勤管理员", "admin", "SEED_ADMIN_PASSWORD", 1}, {"requester", "报修人一", "requester", "SEED_REQUESTER_PASSWORD", 1}, {"requester2", "报修人二", "requester", "SEED_REQUESTER2_PASSWORD", 1}, {"tech", "维修人员一", "technician", "SEED_TECH_PASSWORD", 1}, {"tech2", "维修人员二", "technician", "SEED_TECH2_PASSWORD", 1}, {"other", "隔离报修人", "requester", "SEED_OTHER_PASSWORD", 2}, {"other_admin", "隔离管理员", "admin", "SEED_OTHER_PASSWORD", 2},
	}
	for _, seed := range seeds {
		hash, err := bcrypt.GenerateFromPassword([]byte(c.Passwords[seed.Password]), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT IGNORE INTO users(org_id,username,display_name,role,password_hash) VALUES(?,?,?,?,?)", seed.Org, seed.Username, seed.Name, seed.Role, string(hash)); err != nil {
			return err
		}
	}
	for _, name := range []string{"tech", "tech2"} {
		for _, cat := range []string{"lighting", "electrical", "plumbing"} {
			if _, err = tx.ExecContext(ctx, "INSERT IGNORE INTO technician_categories(user_id,category) SELECT id,? FROM users WHERE username=?", cat, name); err != nil {
				return err
			}
		}
	}
	for _, org := range []int64{1, 2} {
		for _, seed := range []struct{ Role, Name, Prompt string }{
			{"requester", "报修助手", "帮助报修人补全位置和故障现象，解释报修流程。"},
			{"technician", "维修资料助手", "帮助维修人员查阅授权资料中的安全提醒。"},
			{"admin", "后勤资料助手", "帮助管理员核对本组织报修要求，不自行派单或承诺时限。"},
		} {
			if _, err = tx.ExecContext(ctx, "INSERT IGNORE INTO agents(org_id,seed_key,name,role,prompt) VALUES(?,?,?,?,?)", org, seed.Role, seed.Name, seed.Role, seed.Prompt); err != nil {
				return err
			}
		}
	}
	var migrated int
	if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version=6").Scan(&migrated); err != nil {
		return err
	}
	if migrated == 0 {
		if _, err = tx.ExecContext(ctx, "INSERT IGNORE INTO agent_tools(agent_id,tool_name,enabled) SELECT id,?,TRUE FROM agents WHERE seed_key IN ('requester','technician','admin')", MCPQueryOrders); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE agents SET version=version+1 WHERE seed_key IN ('requester','technician','admin')"); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations VALUES(6,UTC_TIMESTAMP(6))"); err != nil {
			return err
		}
	}
	// Extend qualifications only for the two known demo technicians. The
	// migration marker prevents startup from recreating a removed assignment.
	if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version=10").Scan(&migrated); err != nil {
		return err
	}
	if migrated == 0 {
		for name, categories := range map[string][]string{
			"tech":  {"hvac", "building", "other"},
			"tech2": {"doors_windows", "furniture", "network"},
		} {
			for _, category := range categories {
				if _, err = tx.ExecContext(ctx, "INSERT IGNORE INTO technician_categories(user_id,category) SELECT id,? FROM users WHERE username=? AND org_id=1 AND role='technician'", category, name); err != nil {
					return err
				}
			}
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations VALUES(10,UTC_TIMESTAMP(6))"); err != nil {
			return err
		}
	}
	// v12: 预计上门时间列（派单后由维修人员设置，学生和管理员可见）。
	// 全新库由 schema.sql 直接建列，存量库用 ALTER 补齐，因此先查 information_schema 再决定是否加列。
	if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version=12").Scan(&migrated); err != nil {
		return err
	}
	if migrated == 0 {
		var hasExpectedVisit int
		if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='work_orders' AND column_name='expected_visit_at'").Scan(&hasExpectedVisit); err != nil {
			return err
		}
		if hasExpectedVisit == 0 {
			if _, err = tx.ExecContext(ctx, "ALTER TABLE work_orders ADD COLUMN expected_visit_at DATETIME(6) NULL AFTER assignee_id"); err != nil {
				return err
			}
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations VALUES(12,UTC_TIMESTAMP(6))"); err != nil {
			return err
		}
	}
	if err = initializeSkills(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

type execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func writeAudit(ctx context.Context, e execer, requestID string, u *User, action string, resource any, outcome string, meta any) error {
	var org, actor any
	if u != nil {
		org = u.OrgID
		actor = u.ID
	}
	b, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	_, err = e.ExecContext(ctx, "INSERT INTO audit_events(org_id,actor_id,request_id,action,resource_id,outcome,metadata,created_at) VALUES(?,?,?,?,?,?,?,UTC_TIMESTAMP(6))", org, actor, requestID, action, resource, outcome, string(b))
	return err
}
func (s *Server) enrich(ctx context.Context, o *Order) {
	_ = s.DB.QueryRowContext(ctx, "SELECT display_name FROM users WHERE id=? AND org_id=?", o.RequesterID, o.OrgID).Scan(&o.RequesterName)
	if o.AssigneeID != nil {
		_ = s.DB.QueryRowContext(ctx, "SELECT display_name FROM users WHERE id=? AND org_id=?", *o.AssigneeID, o.OrgID).Scan(&o.AssigneeName)
	}
}
func (s *Server) getOrder(ctx context.Context, u User, id int64) (Order, error) {
	q, args := orderFilter(u)
	args = append(args, id)
	o, err := scanOrder(s.DB.QueryRowContext(ctx, "SELECT "+orderColumns+" FROM work_orders WHERE "+q+" AND id=?", args...))
	if err != nil {
		return o, dbError(err)
	}
	s.enrich(ctx, &o)
	return o, nil
}

type draftConfirmation struct {
	MessageID int64 `json:"draft_message_id"`
	Version   int64 `json:"draft_version"`
}

func (s *Server) create(ctx context.Context, u User, i Input, key, requestID string) (Order, bool, error) {
	return s.createWithDraft(ctx, u, i, key, requestID, draftConfirmation{}, nil)
}
func (s *Server) createWithDraft(ctx context.Context, u User, i Input, key, requestID string, ref draftConfirmation, media []repairMedia) (Order, bool, error) {
	var o Order
	if u.Role != "requester" {
		return o, false, denied()
	}
	if err := i.normalize(); err != nil {
		return o, false, err
	}
	if len(key) < 8 || len(key) > 100 || strings.TrimSpace(key) != key {
		return o, false, bad("提交需要8至100字符的幂等键")
	}
	body, _ := json.Marshal(i)
	for _, item := range media {
		body = append(body, item.kind...)
		body = append(body, item.digest[:]...)
	}
	digest := sha256.Sum256(body)
	hash := hex.EncodeToString(digest[:])
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return o, false, err
	}
	defer tx.Rollback()
	var draft *RepairDraft
	if ref.MessageID != 0 || ref.Version != 0 {
		var cid int64
		err = tx.QueryRowContext(ctx, "SELECT d.conversation_id FROM repair_drafts d JOIN conversations c ON c.id=d.conversation_id WHERE d.message_id=? AND c.org_id=? AND c.owner_id=?", ref.MessageID, u.OrgID, u.ID).Scan(&cid)
		if err != nil {
			return o, false, dbError(err)
		}
		if err = s.lockDraftConversation(ctx, tx, u, cid); err != nil {
			return o, false, err
		}
		d, e := scanDraft(tx.QueryRowContext(ctx, "SELECT "+draftColumns+" FROM repair_drafts d LEFT JOIN work_orders o ON o.id=d.order_id WHERE d.message_id=? FOR UPDATE", ref.MessageID))
		if e != nil {
			return o, false, dbError(e)
		}
		if d.Version != ref.Version || d.Input != i || d.Key != key {
			return o, false, draftConflict()
		}
		if d.Status == "submitted" && d.OrderID != nil {
			// The submit audit survives expiry of the short-lived idempotency record.
			// Drafts submitted before attachment support only accepted text.
			var storedHash sql.NullString
			err = tx.QueryRowContext(ctx, "SELECT JSON_UNQUOTE(JSON_EXTRACT(metadata,'$.request_hash')) FROM audit_events WHERE org_id=? AND actor_id=? AND action='draft.submit' AND resource_id=? ORDER BY id DESC LIMIT 1", u.OrgID, u.ID, d.MessageID).Scan(&storedHash)
			if err != nil {
				return o, false, err
			}
			if (storedHash.Valid && storedHash.String != hash) || (!storedHash.Valid && len(media) > 0) {
				return o, false, &Problem{409, "idempotency_conflict", "同一提交标识的内容已变化，请查看已提交的工单"}
			}
			o, err = scanOrder(tx.QueryRowContext(ctx, "SELECT "+orderColumns+" FROM work_orders WHERE id=? AND org_id=? AND requester_id=?", *d.OrderID, u.OrgID, u.ID))
			if err != nil {
				return o, false, err
			}
			if err = tx.Commit(); err != nil {
				return o, false, err
			}
			s.enrich(ctx, &o)
			return o, true, nil
		}
		if d.Status != "active" {
			return o, false, draftConflict()
		}
		draft = &d
	}
	linkDraft := func(id int64) error {
		if draft == nil {
			return nil
		}
		_, e := tx.ExecContext(ctx, "UPDATE repair_drafts SET status='submitted',order_id=? WHERE message_id=?", id, draft.MessageID)
		if e == nil {
			e = writeAudit(ctx, tx, requestID, &u, "draft.submit", draft.MessageID, "success", map[string]any{"work_order_id": id, "version": draft.Version, "request_hash": hash})
		}
		return e
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM idempotency_records WHERE org_id=? AND user_id=? AND idem_key=? AND expires_at<=UTC_TIMESTAMP(6)", u.OrgID, u.ID, key); err != nil {
		return o, false, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT IGNORE INTO idempotency_records(org_id,user_id,idem_key,request_hash,expires_at) VALUES(?,?,?,?,DATE_ADD(UTC_TIMESTAMP(6),INTERVAL 24 HOUR))", u.OrgID, u.ID, key, hash); err != nil {
		return o, false, err
	}
	var existingHash string
	var existing sql.NullInt64
	if err = tx.QueryRowContext(ctx, "SELECT request_hash,work_order_id FROM idempotency_records WHERE org_id=? AND user_id=? AND idem_key=? FOR UPDATE", u.OrgID, u.ID, key).Scan(&existingHash, &existing); err != nil {
		return o, false, err
	}
	if existingHash != hash {
		return o, false, &Problem{409, "idempotency_conflict", "同一提交标识的内容已变化"}
	}
	if existing.Valid {
		o, err = scanOrder(tx.QueryRowContext(ctx, "SELECT "+orderColumns+" FROM work_orders WHERE id=? AND org_id=? AND requester_id=?", existing.Int64, u.OrgID, u.ID))
		if err != nil {
			return o, false, err
		}
		if err = linkDraft(o.ID); err != nil {
			return o, false, err
		}
		if err = tx.Commit(); err != nil {
			return o, false, err
		}
		s.enrich(ctx, &o)
		return o, true, nil
	}
	var sourceRecord int64
	if i.SourceOrderID != 0 || i.SourceVersion != 0 {
		if ref.MessageID != 0 || i.SourceOrderID < 1 || i.SourceVersion < 1 {
			return o, false, bad("复发报修关联无效")
		}
		source, e := scanOrder(tx.QueryRowContext(ctx, "SELECT "+orderColumns+" FROM work_orders WHERE id=? AND org_id=? AND requester_id=? FOR UPDATE", i.SourceOrderID, u.OrgID, u.ID))
		if e != nil {
			return o, false, dbError(e)
		}
		if source.Status != "closed" || source.Version != i.SourceVersion {
			return o, false, conflict()
		}
		sourceRecord, e = latestRepairID(ctx, tx, source.ID)
		if e != nil {
			return o, false, e
		}
		if sourceRecord == 0 {
			return o, false, conflict()
		}
		var child int64
		e = tx.QueryRowContext(ctx, "SELECT work_order_id FROM work_order_recurrences WHERE source_record_id=?", sourceRecord).Scan(&child)
		if e == nil {
			return o, false, &Problem{409, "recurrence_exists", "这次维修已有复发报修，请打开原工单查看。"}
		}
		if e != sql.ErrNoRows {
			return o, false, e
		}
	}
	number := "RP" + time.Now().UTC().Format("20060102") + randomHex(8)
	res, err := tx.ExecContext(ctx, "INSERT INTO work_orders(number,org_id,requester_id,category,location,description,status,created_at,updated_at) VALUES(?,?,?,?,?,?,'submitted',UTC_TIMESTAMP(6),UTC_TIMESTAMP(6))", number, u.OrgID, u.ID, i.Category, i.Location, i.Description)
	if err != nil {
		return o, false, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return o, false, err
	}
	if sourceRecord != 0 {
		if _, err = tx.ExecContext(ctx, "INSERT INTO work_order_recurrences(work_order_id,source_order_id,source_record_id) VALUES(?,?,?)", id, i.SourceOrderID, sourceRecord); err != nil {
			return o, false, err
		}
	}
	for _, item := range media {
		if _, err := tx.ExecContext(ctx, "INSERT INTO work_order_media(work_order_id,kind,content_type,content) VALUES(?,?,?,?)", id, item.kind, item.contentType, item.data); err != nil {
			return o, false, err
		}
	}
	if _, err = tx.ExecContext(ctx, "UPDATE idempotency_records SET work_order_id=? WHERE org_id=? AND user_id=? AND idem_key=?", id, u.OrgID, u.ID, key); err != nil {
		return o, false, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO work_order_events(work_order_id,actor_id,action,from_status,to_status,note,created_at) VALUES(?,?,'create','','submitted','',UTC_TIMESTAMP(6))", id, u.ID); err != nil {
		return o, false, err
	}
	metadata := map[string]any{"to": "submitted", "media_count": len(media)}
	if sourceRecord != 0 {
		metadata["source_order_id"] = i.SourceOrderID
		metadata["source_record_id"] = sourceRecord
	}
	if err = writeAudit(ctx, tx, requestID, &u, "work_order.create", id, "success", metadata); err != nil {
		return o, false, err
	}
	o, err = scanOrder(tx.QueryRowContext(ctx, "SELECT "+orderColumns+" FROM work_orders WHERE id=?", id))
	if err != nil {
		return o, false, err
	}
	if err = linkDraft(o.ID); err != nil {
		return o, false, err
	}
	if err = tx.Commit(); err != nil {
		return o, false, err
	}
	s.enrich(ctx, &o)
	return o, false, nil
}
func (s *Server) update(ctx context.Context, u User, id int64, action string, a Action, requestID string) (Order, error) {
	var o Order
	if actionRole(action) == "" {
		return o, invisible()
	}
	if u.Role != actionRole(action) {
		return o, denied()
	}
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return o, err
	}
	defer tx.Rollback()
	q, args := orderFilter(u)
	args = append(args, id)
	o, err = scanOrder(tx.QueryRowContext(ctx, "SELECT "+orderColumns+" FROM work_orders WHERE "+q+" AND id=? FOR UPDATE", args...))
	if err != nil {
		return o, dbError(err)
	}
	next, err := transition(o, u, action, &a)
	if err != nil {
		return o, err
	}
	if err = finishVisitForOrder(ctx, tx, o, action, next); err != nil {
		return o, err
	}
	assignee := o.AssigneeID
	if action == "assign" || action == "reassign" {
		var qualifiedID int64
		err = tx.QueryRowContext(ctx, "SELECT u.id FROM users u JOIN technician_categories c ON c.user_id=u.id WHERE u.id=? AND u.org_id=? AND u.enabled=TRUE AND u.role='technician' AND c.category=? FOR SHARE", a.TechnicianID, u.OrgID, o.Category).Scan(&qualifiedID)
		if err == sql.ErrNoRows {
			return o, bad("维修人员不可用或类别不匹配")
		}
		if err != nil {
			return o, err
		}
		if assignee != nil && *assignee == a.TechnicianID && action == "reassign" {
			return o, bad("请选择另一名维修人员")
		}
		assignee = &a.TechnicianID
	}
	if action == "reopen" {
		assignee = nil
	}
	if action == "resubmit" {
		o.Category = a.Category
		o.Location = a.Location
		o.Description = a.Description
	}
	result, err := tx.ExecContext(ctx, "UPDATE work_orders SET category=?,location=?,description=?,status=?,assignee_id=?,version=version+1,updated_at=UTC_TIMESTAMP(6) WHERE id=? AND org_id=? AND version=?", o.Category, o.Location, o.Description, next, assignee, id, u.OrgID, a.Version)
	if err != nil {
		return o, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return o, err
	}
	if n != 1 {
		return o, conflict()
	}
	note := a.Reason
	if action == "records" || action == "complete" {
		if _, err = tx.ExecContext(ctx, "INSERT INTO repair_records(work_order_id,actor_id,measures,result,created_at) VALUES(?,?,?,?,UTC_TIMESTAMP(6))", id, u.ID, a.Measures, a.Result); err != nil {
			return o, err
		}
		note = a.Result
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO work_order_events(work_order_id,actor_id,action,from_status,to_status,note,assignee_id,created_at) VALUES(?,?,?,?,?,?,?,UTC_TIMESTAMP(6))", id, u.ID, action, o.Status, next, note, assignee); err != nil {
		return o, err
	}
	metadata := map[string]any{"from": o.Status, "to": next, "assignee_id": assignee, "version": a.Version + 1}
	if action == "reopen" {
		record, e := latestRepairID(ctx, tx, id)
		if e != nil {
			return o, e
		}
		if record != 0 {
			metadata["source_record_id"] = record
		}
	}
	if err = writeAudit(ctx, tx, requestID, &u, "work_order."+action, id, "success", metadata); err != nil {
		return o, err
	}
	o, err = scanOrder(tx.QueryRowContext(ctx, "SELECT "+orderColumns+" FROM work_orders WHERE id=?", id))
	if err != nil {
		return o, err
	}
	if err = tx.Commit(); err != nil {
		return o, err
	}
	s.enrich(ctx, &o)
	return o, nil
}
