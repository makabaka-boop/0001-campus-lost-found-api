package model

import (
	"testing"
	"time"
)

func TestCreateItemInputValidate(t *testing.T) {
	future := time.Now().Add(time.Hour)
	cases := []struct {
		name    string
		in      CreateItemInput
		wantKey string
	}{
		{"missing title", CreateItemInput{ItemType: ItemTypeLost, Category: "手机", Location: "食堂", ContactName: "张三", ContactType: ContactPhone, ContactValue: "13800138000"}, "title"},
		{"invalid category", CreateItemInput{ItemType: ItemTypeLost, Title: "手机", Category: "不存在", Location: "食堂", ContactName: "张三", ContactType: ContactPhone, ContactValue: "13800138000"}, "category"},
		{"bad phone", CreateItemInput{ItemType: ItemTypeLost, Title: "手机", Category: "手机", Location: "食堂", ContactName: "张三", ContactType: ContactPhone, ContactValue: "123"}, "contact_value"},
		{"bad email", CreateItemInput{ItemType: ItemTypeLost, Title: "手机", Category: "手机", Location: "食堂", ContactName: "张三", ContactType: ContactEmail, ContactValue: "not-an-email"}, "contact_value"},
		{"future time", CreateItemInput{ItemType: ItemTypeLost, Title: "手机", Category: "手机", Location: "食堂", ContactName: "张三", ContactType: ContactPhone, ContactValue: "13800138000", OccurredAt: &future}, "occurred_at"},
		{"description too long", CreateItemInput{ItemType: ItemTypeLost, Title: "手机", Category: "手机", Location: "食堂", ContactName: "张三", ContactType: ContactPhone, ContactValue: "13800138000", Description: string(make([]byte, 1001))}, "description"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := tc.in.Validate()
			if _, ok := d[tc.wantKey]; !ok {
				t.Fatalf("expected key %q in details, got %v", tc.wantKey, d)
			}
		})
	}
}

func TestCreateItemInputValidateOK(t *testing.T) {
	in := CreateItemInput{
		ItemType: ItemTypeFound, Title: "黑色钱包", Category: "钱包", Location: "图书馆",
		ContactName: "李四", ContactType: ContactPhone, ContactValue: "13900139000",
	}
	if d := in.Validate(); len(d) != 0 {
		t.Fatalf("expected no errors, got %v", d)
	}
}

func TestCanTransitItemStatus(t *testing.T) {
	if err := CanTransitItemStatus(ItemStatusOpen, ItemStatusClosed, ItemTypeFound); err != nil {
		t.Fatalf("OPEN->CLOSED should be legal: %v", err)
	}
	if err := CanTransitItemStatus(ItemStatusClosed, ItemStatusClaimed, ItemTypeFound); err == nil {
		t.Fatal("CLOSED->CLAIMED should be rejected")
	}
	if err := CanTransitItemStatus(ItemStatusOpen, ItemStatusReturned, ItemTypeFound); err == nil {
		t.Fatal("FOUND->RETURNED should be rejected")
	}
	if err := CanTransitItemStatus(ItemStatusOpen, ItemStatusClaimed, ItemTypeFound); err != nil {
		t.Fatalf("FOUND->CLAIMED should be legal: %v", err)
	}
	if err := CanTransitItemStatus(ItemStatusOpen, ItemStatusReturned, ItemTypeLost); err != nil {
		t.Fatalf("LOST->RETURNED should be legal: %v", err)
	}
	if err := CanTransitItemStatus(ItemStatusOpen, ItemStatusClaimed, ItemTypeLost); err == nil {
		t.Fatal("LOST->CLAIMED should be rejected")
	}
}
