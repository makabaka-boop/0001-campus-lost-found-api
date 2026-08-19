package service

import (
	"context"
	"path/filepath"
	"testing"

	"campus-lost-found/internal/model"
	"campus-lost-found/internal/store"
)

func newTestService(t *testing.T) (*Service, *store.DB) {
	t.Helper()
	db, err := store.New(filepath.Join(t.TempDir(), "svc.db"))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return New(db), db
}

func validItemInput() model.CreateItemInput {
	return model.CreateItemInput{
		ItemType: model.ItemTypeFound, Title: "黑色钱包", Category: "钱包", Location: "图书馆",
		ContactName: "张三", ContactType: model.ContactPhone, ContactValue: "13800138000",
	}
}

func TestDuplicateItem(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	actor := model.Actor{ID: "u1", Name: "张三", Role: model.RoleUser}
	in := validItemInput()

	if _, _, err := svc.CreateItem(ctx, in, actor); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, _, err := svc.CreateItem(ctx, in, actor); err == nil {
		t.Fatal("expected duplicate conflict")
	}
}

func TestDuplicateItemScopedToPublisher(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	in := validItemInput()

	first := model.Actor{ID: "u1", Name: "张三", Role: model.RoleUser}
	if _, _, err := svc.CreateItem(ctx, in, first); err != nil {
		t.Fatalf("first create: %v", err)
	}

	// A different publisher creating the same item_type + title must be allowed.
	second := model.Actor{ID: "u2", Name: "李四", Role: model.RoleUser}
	if _, _, err := svc.CreateItem(ctx, in, second); err != nil {
		t.Fatalf("different publisher should not be rejected as duplicate: %v", err)
	}
}

func TestDuplicateItemSamePublisherDifferentTypeAllowed(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	actor := model.Actor{ID: "u1", Name: "张三", Role: model.RoleUser}

	in := validItemInput() // FOUND
	if _, _, err := svc.CreateItem(ctx, in, actor); err != nil {
		t.Fatalf("first create: %v", err)
	}

	// Same publisher, same title but different item_type must be allowed.
	in.ItemType = model.ItemTypeLost
	if _, _, err := svc.CreateItem(ctx, in, actor); err != nil {
		t.Fatalf("different item_type should not collide: %v", err)
	}
}

func TestDuplicatePendingClaim(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	it, _, err := svc.CreateItem(ctx, validItemInput(), model.Actor{ID: "p1", Name: "张三", Role: model.RoleUser})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	claimIn := model.CreateClaimInput{
		ApplicantName: "失主", ContactType: model.ContactPhone,
		ContactValue: "13900139000", FeatureDesc: "有身份证",
	}
	actor := model.Actor{ID: "c1", Name: "失主", Role: model.RoleUser}
	if _, err := svc.CreateClaim(ctx, it.ID, claimIn, actor); err != nil {
		t.Fatalf("first claim: %v", err)
	}
	if _, err := svc.CreateClaim(ctx, it.ID, claimIn, actor); err == nil {
		t.Fatal("expected duplicate pending claim conflict")
	}
}

func TestReviewApproveAndAudit(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	it, createLogs, err := svc.CreateItem(ctx, validItemInput(), model.Actor{ID: "p1", Name: "张三", Role: model.RoleUser})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(createLogs) != 1 || createLogs[0].Operation != model.OpCreate {
		t.Fatalf("expected 1 CREATE log, got %v", createLogs)
	}

	claim, err := svc.CreateClaim(ctx, it.ID, model.CreateClaimInput{
		ApplicantName: "失主", ContactType: model.ContactPhone,
		ContactValue: "13900139000", FeatureDesc: "有身份证",
	}, model.Actor{ID: "c1", Name: "失主", Role: model.RoleUser})
	if err != nil {
		t.Fatalf("claim: %v", err)
	}

	admin := model.Actor{ID: "a1", Name: "管理员", Role: model.RoleAdmin}
	_, updatedItem, err := svc.ReviewClaim(ctx, claim.ID, "approve", "确认", admin)
	if err != nil {
		t.Fatalf("review: %v", err)
	}
	if updatedItem.Status != model.ItemStatusClaimed {
		t.Fatalf("expected CLAIMED, got %s", updatedItem.Status)
	}

	logs, err := svc.ListChangeLogs(ctx, it.ID)
	if err != nil {
		t.Fatalf("logs: %v", err)
	}
	var sawStatus bool
	for _, l := range logs {
		if l.Field == "status" && l.NewValue == model.ItemStatusClaimed {
			sawStatus = true
		}
	}
	if !sawStatus {
		t.Fatal("expected a status changelog to CLAIMED")
	}
}

func TestVersionConflict(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	it, _, err := svc.CreateItem(ctx, validItemInput(), model.Actor{ID: "p1", Name: "张三", Role: model.RoleUser})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	admin := model.Actor{ID: "a1", Name: "管理员", Role: model.RoleAdmin}
	if _, err := svc.UpdateItemStatus(ctx, it.ID, model.ItemStatusClosed, "过期", admin); err != nil {
		t.Fatalf("first close: %v", err)
	}
	// second close should conflict (terminal state)
	if _, err := svc.UpdateItemStatus(ctx, it.ID, model.ItemStatusClosed, "again", admin); err == nil {
		t.Fatal("expected conflict on terminal state")
	}
}

func TestPagination(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		in := validItemInput()
		in.Title = "物品" + string(rune('A'+i))
		if _, _, err := svc.CreateItem(ctx, in, model.Actor{ID: "p1", Name: "张三", Role: model.RoleUser}); err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}
	res, err := svc.ListItems(ctx, store.ItemFilter{Page: 1, PageSize: 2}, model.RoleAdmin)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if res.Total != 5 {
		t.Fatalf("total = %d", res.Total)
	}
	if len(res.Items) != 2 {
		t.Fatalf("page items = %d", len(res.Items))
	}
}
