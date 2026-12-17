package mail

import (
	"strings"
	"testing"
)

func TestMBox(t *testing.T) {
	data := []byte(`From a@example.com Mon Dec 14 10:00:00 2026
From: a@example.com
To: b@example.com
Subject: one
Date: Mon, 14 Dec 2026 10:00:00 +0800
MIME-Version: 1.0
Content-Type: text/plain; charset=utf-8

first body
From a@example.com Mon Dec 14 10:01:00 2026
From: a@example.com
To: b@example.com
Subject: two
Date: Mon, 14 Dec 2026 10:01:00 +0800
MIME-Version: 1.0
Content-Type: text/plain; charset=utf-8

second body
`)
	msgs := parseMBox(data)
	if len(msgs) != 2 {
		t.Fatalf("msgs=%d", len(msgs))
	}
	if msgs[0].Subject != "one" || msgs[1].Subject != "two" {
		t.Fatalf("subjects=%q %q", msgs[0].Subject, msgs[1].Subject)
	}
	page := buildMBoxHTML("a.mbox", msgs)
	if !strings.Contains(page, "first body") || !strings.Contains(page, "two") {
		t.Fatalf("mbox html missing body")
	}
}
