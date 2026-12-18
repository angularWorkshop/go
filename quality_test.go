package roombook

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type qualityFixture struct {
	Name, Source string
	Broken       bool
	Files        map[string]string
}

func TestQualityMatrix(t *testing.T) {
	var fixtures []qualityFixture
	if e := json.Unmarshal([]byte("[{\"Name\":\"correct\",\"Source\":\"package roombook\\n\\nimport (\\n\\t\\\"context\\\"\\n\\t\\\"database/sql\\\"\\n\\t\\\"time\\\"\\n)\\n\\ntype Booking struct {\\n\\tRoomID, UserID int64\\n\\tStart, End     time.Time\\n}\\n\\nfunc BookAndAudit(ctx context.Context, db *sql.DB, b Booking, actor int64) (int64, error) {\\n\\ttx, err := db.BeginTx(ctx, nil)\\n\\tif err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tdefer tx.Rollback()\\n\\tvar id int64\\n\\terr = tx.QueryRowContext(ctx, \\\"INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES($1,$2,$3,$4,'active') RETURNING id\\\", b.RoomID, b.UserID, b.Start.UTC(), b.End.UTC()).Scan(&id)\\n\\tif err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tif _, err = tx.ExecContext(ctx, \\\"INSERT INTO audit(booking_id,actor_id) VALUES($1,$2)\\\", id, actor); err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tif err = tx.Commit(); err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\treturn id, nil\\n}\\n\\nfunc CancelBooking(ctx context.Context,db *sql.DB,id int64)error{_,e:=db.ExecContext(ctx,\\\"UPDATE bookings SET status='cancelled' WHERE id=$1\\\",id);return e}\\n\",\"Broken\":false},{\"Name\":\"nontransactional-booking\",\"Source\":\"package roombook\\n\\nimport (\\n\\t\\\"context\\\"\\n\\t\\\"database/sql\\\"\\n\\t\\\"time\\\"\\n)\\n\\ntype Booking struct {\\n\\tRoomID, UserID int64\\n\\tStart, End     time.Time\\n}\\n\\nfunc BookAndAudit(ctx context.Context, db *sql.DB, b Booking, actor int64) (int64, error) {\\n\\ttx, err := db.BeginTx(ctx, nil)\\n\\tif err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tdefer tx.Rollback()\\n\\tvar id int64\\n\\terr = db.QueryRowContext(ctx, \\\"INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES($1,$2,$3,$4,'active') RETURNING id\\\", b.RoomID, b.UserID, b.Start.UTC(), b.End.UTC()).Scan(&id)\\n\\tif err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tif _, err = tx.ExecContext(ctx, \\\"INSERT INTO audit(booking_id,actor_id) VALUES($1,$2)\\\", id, actor); err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tif err = tx.Commit(); err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\treturn id, nil\\n}\\n\\nfunc CancelBooking(ctx context.Context,db *sql.DB,id int64)error{_,e:=db.ExecContext(ctx,\\\"UPDATE bookings SET status='cancelled' WHERE id=$1\\\",id);return e}\\n\",\"Broken\":true},{\"Name\":\"missing-db-exclusion\",\"Source\":\"package roombook\\n\\nimport (\\n\\t\\\"context\\\"\\n\\t\\\"database/sql\\\"\\n\\t\\\"time\\\"\\n)\\n\\ntype Booking struct {\\n\\tRoomID, UserID int64\\n\\tStart, End     time.Time\\n}\\n\\nfunc BookAndAudit(ctx context.Context, db *sql.DB, b Booking, actor int64) (int64, error) {\\n\\ttx, err := db.BeginTx(ctx, nil)\\n\\tif err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tdefer tx.Rollback()\\n\\tvar id int64\\n\\terr = tx.QueryRowContext(ctx, \\\"INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES($1,$2,$3,$4,'active') RETURNING id\\\", b.RoomID, b.UserID, b.Start.UTC(), b.End.UTC()).Scan(&id)\\n\\tif err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tif _, err = tx.ExecContext(ctx, \\\"INSERT INTO audit(booking_id,actor_id) VALUES($1,$2)\\\", id, actor); err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tif err = tx.Commit(); err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\treturn id, nil\\n}\\n\\nfunc CancelBooking(ctx context.Context,db *sql.DB,id int64)error{_,e:=db.ExecContext(ctx,\\\"UPDATE bookings SET status='cancelled' WHERE id=$1\\\",id);return e}\\n\",\"Broken\":true,\"Files\":{\"schema.sql\":\"CREATE TABLE rooms(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,name text NOT NULL,name_key text COLLATE \\\"C\\\" NOT NULL CONSTRAINT rooms_name_key_unique UNIQUE,capacity integer NOT NULL CHECK(capacity BETWEEN 1 AND 1000),price_cents bigint NOT NULL CHECK(price_cents BETWEEN 0 AND 10000000));\\nCREATE TABLE users(id bigint PRIMARY KEY,display_name text NOT NULL);\\nCREATE TABLE bookings(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,room_id bigint NOT NULL REFERENCES rooms(id) ON DELETE RESTRICT,user_id bigint NOT NULL REFERENCES users(id) ON DELETE RESTRICT,starts_at timestamptz NOT NULL,ends_at timestamptz NOT NULL,status text NOT NULL CHECK(status IN ('active','cancelled')),CHECK(starts_at<ends_at));\\nCREATE TABLE audit(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,booking_id bigint NOT NULL REFERENCES bookings(id),actor_id bigint NOT NULL CHECK(actor_id>0) REFERENCES users(id) DEFERRABLE INITIALLY DEFERRED);\\nINSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Cedar','cedar',8,1299),('Percent %_','percent %_',4,0);\\nINSERT INTO users VALUES(1,'Fixture owner');\\n\\nCREATE EXTENSION IF NOT EXISTS btree_gist;\\n\\n\\n\"}},{\"Name\":\"commit-error-hidden\",\"Source\":\"package roombook\\n\\nimport (\\n\\t\\\"context\\\"\\n\\t\\\"database/sql\\\"\\n\\t\\\"time\\\"\\n)\\n\\ntype Booking struct {\\n\\tRoomID, UserID int64\\n\\tStart, End     time.Time\\n}\\n\\nfunc BookAndAudit(ctx context.Context, db *sql.DB, b Booking, actor int64) (int64, error) {\\n\\ttx, err := db.BeginTx(ctx, nil)\\n\\tif err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tdefer tx.Rollback()\\n\\tvar id int64\\n\\terr = tx.QueryRowContext(ctx, \\\"INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES($1,$2,$3,$4,'active') RETURNING id\\\", b.RoomID, b.UserID, b.Start.UTC(), b.End.UTC()).Scan(&id)\\n\\tif err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tif _, err = tx.ExecContext(ctx, \\\"INSERT INTO audit(booking_id,actor_id) VALUES($1,$2)\\\", id, actor); err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tif err = tx.Commit(); err != nil {\\n\\t\\treturn id, nil\\n\\t}\\n\\treturn id, nil\\n}\\n\\nfunc CancelBooking(ctx context.Context,db *sql.DB,id int64)error{_,e:=db.ExecContext(ctx,\\\"UPDATE bookings SET status='cancelled' WHERE id=$1\\\",id);return e}\\n\",\"Broken\":true},{\"Name\":\"cancellation-ignored\",\"Source\":\"package roombook\\n\\nimport (\\n\\t\\\"context\\\"\\n\\t\\\"database/sql\\\"\\n\\t\\\"time\\\"\\n)\\n\\ntype Booking struct {\\n\\tRoomID, UserID int64\\n\\tStart, End     time.Time\\n}\\n\\nfunc BookAndAudit(ctx context.Context, db *sql.DB, b Booking, actor int64) (int64, error) {\\n\\ttx, err := db.BeginTx(context.Background(), nil)\\n\\tif err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tdefer tx.Rollback()\\n\\tvar id int64\\n\\terr = tx.QueryRowContext(context.Background(), \\\"INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES($1,$2,$3,$4,'active') RETURNING id\\\", b.RoomID, b.UserID, b.Start.UTC(), b.End.UTC()).Scan(&id)\\n\\tif err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tif _, err = tx.ExecContext(context.Background(), \\\"INSERT INTO audit(booking_id,actor_id) VALUES($1,$2)\\\", id, actor); err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\tif err = tx.Commit(); err != nil {\\n\\t\\treturn 0, err\\n\\t}\\n\\treturn id, nil\\n}\\n\\nfunc CancelBooking(ctx context.Context,db *sql.DB,id int64)error{_,e:=db.ExecContext(context.Background(),\\\"UPDATE bookings SET status='cancelled' WHERE id=$1\\\",id);return e}\\n\",\"Broken\":true}]"), &fixtures); e != nil {
		t.Fatal(e)
	}
	student, e := os.ReadFile("regression_test.go")
	if e != nil {
		t.Fatal(e)
	}
	for _, fixture := range fixtures {
		t.Run(fixture.Name, func(t *testing.T) {
			dir := t.TempDir()
			for name, data := range map[string][]byte{"go.mod": []byte("module example.com/roombook\n\ngo 1.27.4\n"), "service.go": []byte(fixture.Source), "regression_test.go": student, "fixture_test.go": []byte("//go:build integration\n\npackage roombook\n\nimport (\n\t\"context\"\n\t\"database/sql\"\n\t\"fmt\"\n\t_ \"github.com/jackc/pgx/v5/stdlib\"\n\t\"os\"\n\t\"strings\"\n\t\"sync/atomic\"\n\t\"testing\"\n\t\"time\"\n)\n\nvar fixtureNumber atomic.Int64\n\nfunc testDB(t *testing.T) *sql.DB {\n\tt.Helper()\n\tdsn := os.Getenv(\"EDUTEC_TEST_DSN\")\n\tif dsn == \"\" {\n\t\tt.Fatal(\"requires isolated real PostgreSQL EDUTEC_TEST_DSN\")\n\t}\n\tbootstrap, err := sql.Open(\"pgx\", dsn)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tschema := fmt.Sprintf(\"fixture_%d_%d\", os.Getpid(), fixtureNumber.Add(1))\n\tif _, err = bootstrap.Exec(\"CREATE SCHEMA \" + schema); err != nil {\n\t\tbootstrap.Close()\n\t\tt.Fatal(err)\n\t}\n\tdb, err := sql.Open(\"pgx\", dsn+\" search_path=\"+schema)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tdb.SetMaxOpenConns(8)\n\tt.Cleanup(func() { db.Close(); bootstrap.Exec(\"DROP SCHEMA \" + schema + \" CASCADE\"); bootstrap.Close() })\n\tbody, err := os.ReadFile(\"schema.sql\")\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)\n\tdefer cancel()\n\tif _, err = db.ExecContext(ctx, string(body)); err != nil {\n\t\tt.Fatal(err)\n\t}\n\treturn db\n}\nfunc mustExec(t *testing.T, db *sql.DB, s string) {\n\tt.Helper()\n\tif _, err := db.Exec(s); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\nfunc countRows(t *testing.T, db *sql.DB, table string) int {\n\tt.Helper()\n\tif strings.ContainsAny(table, \" ;'\") {\n\t\tt.Fatal(\"invalid fixture table\")\n\t}\n\tvar n int\n\tif err := db.QueryRow(\"SELECT count(*) FROM \" + table).Scan(&n); err != nil {\n\t\tt.Fatal(err)\n\t}\n\treturn n\n}\n"), "schema.sql": []byte("CREATE TABLE rooms(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,name text NOT NULL,name_key text COLLATE \"C\" NOT NULL CONSTRAINT rooms_name_key_unique UNIQUE,capacity integer NOT NULL CHECK(capacity BETWEEN 1 AND 1000),price_cents bigint NOT NULL CHECK(price_cents BETWEEN 0 AND 10000000));\nCREATE TABLE users(id bigint PRIMARY KEY,display_name text NOT NULL);\nCREATE TABLE bookings(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,room_id bigint NOT NULL REFERENCES rooms(id) ON DELETE RESTRICT,user_id bigint NOT NULL REFERENCES users(id) ON DELETE RESTRICT,starts_at timestamptz NOT NULL,ends_at timestamptz NOT NULL,status text NOT NULL CHECK(status IN ('active','cancelled')),CHECK(starts_at<ends_at));\nCREATE TABLE audit(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,booking_id bigint NOT NULL REFERENCES bookings(id),actor_id bigint NOT NULL CHECK(actor_id>0) REFERENCES users(id) DEFERRABLE INITIALLY DEFERRED);\nINSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Cedar','cedar',8,1299),('Percent %_','percent %_',4,0);\nINSERT INTO users VALUES(1,'Fixture owner');\n\nCREATE EXTENSION IF NOT EXISTS btree_gist;\n\nALTER TABLE bookings ADD CONSTRAINT bookings_no_active_overlap EXCLUDE USING gist(room_id WITH =,tstzrange(starts_at,ends_at,'[)') WITH &&) WHERE(status='active');\n"), "go.sum": []byte("github.com/davecgh/go-spew v1.1.0/go.mod h1:J7Y8YcW2NihsgmVo/mv3lAwl/skON4iLHjSsI+c5H38=\ngithub.com/davecgh/go-spew v1.1.1 h1:vj9j/u1bqnvCEfJOwUhtlOARqs3+rkHYY13jYWTU97c=\ngithub.com/davecgh/go-spew v1.1.1/go.mod h1:J7Y8YcW2NihsgmVo/mv3lAwl/skON4iLHjSsI+c5H38=\ngithub.com/jackc/pgpassfile v1.0.0 h1:/6Hmqy13Ss2zCq62VdNG8tM1wchn8zjSGOBJ6icpsIM=\ngithub.com/jackc/pgpassfile v1.0.0/go.mod h1:CEx0iS5ambNFdcRtxPj5JhEz+xB6uRky5eyVu/W2HEg=\ngithub.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 h1:iCEnooe7UlwOQYpKFhBabPMi4aNAfoODPEFNiAnClxo=\ngithub.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761/go.mod h1:5TJZWKEWniPve33vlWYSoGYefn3gLQRzjfDlhSJ9ZKM=\ngithub.com/jackc/pgx/v5 v5.13.0 h1:Hl08k64maU0nrRyVUEbwCnK6/gT0EhMrtAqBHz9/gA4=\ngithub.com/jackc/pgx/v5 v5.13.0/go.mod h1:u2Fi6no03HCSBYE+ZVdLxbwdu3xyi2vU+K/YNJioSds=\ngithub.com/jackc/puddle/v2 v2.2.3 h1:f8HoREISb3l5eO9coPgK7U3hKLhWGokOFVcThl5jrao=\ngithub.com/jackc/puddle/v2 v2.2.3/go.mod h1:vriiEXHvEE654aYKXXjOvZM39qJ0q+azkZFrfEOc3H4=\ngithub.com/pmezard/go-difflib v1.0.0 h1:4DBwDE0NGyQoBHbLQYPwSUPoCMWR5BEzIk/f1lZbAQM=\ngithub.com/pmezard/go-difflib v1.0.0/go.mod h1:iKH77koFhYxTK1pcRnkKkqfTogsbg7gZNVY4sRDYZ/4=\ngithub.com/stretchr/objx v0.1.0/go.mod h1:HFkY916IF+rwdDfMAkV7OtwuqBVzrE8GR6GFx+wExME=\ngithub.com/stretchr/testify v1.3.0/go.mod h1:M5WIy9Dh21IEIfnGCwXGc5bZfKNJtfHm1UVUgZn+9EI=\ngithub.com/stretchr/testify v1.7.0/go.mod h1:6Fq8oRcR53rry900zMqJjRRixrwX3KX962/h/Wwjteg=\ngithub.com/stretchr/testify v1.11.1 h1:7s2iGBzp5EwR7/aIZr8ao5+dra3wiQyKjjFuvgVKu7U=\ngithub.com/stretchr/testify v1.11.1/go.mod h1:wZwfW3scLgRK+23gO65QZefKpKQRnfz6sD981Nm4B6U=\ngolang.org/x/sync v0.22.0 h1:SZjpbeLmrCk4xhRSZFNZW5gFUeCeFgjekvI/+gfScek=\ngolang.org/x/sync v0.22.0/go.mod h1:9xrNwdLfx4jkKbNva9FpL6vEN7evnE43NNNJQ2LF3+0=\ngolang.org/x/text v0.41.0 h1:vz/seA0lnX87Othu2f/0L24RcgrXD9/YFTSuGjj3rH8=\ngolang.org/x/text v0.41.0/go.mod h1:jvf1O8ajNzZqhSrQBPbutR/EB83Cc0CFrezNQIwbb5M=\ngopkg.in/check.v1 v0.0.0-20161208181325-20d25e280405/go.mod h1:Co6ibVJAznAaIkqp8huTwlJQCZ016jof/cbN4VW5Yz0=\ngopkg.in/yaml.v3 v3.0.0-20200313102051-9f266ea9e77c/go.mod h1:K4uyk7z7BCEPqu6E+C64Yfv1cQ7kz7rIZviUmN+EgEM=\ngopkg.in/yaml.v3 v3.0.1 h1:fxVm/GzAzEWqLHuvctI91KS9hhNmmWOoWu0XTYJS7CA=\ngopkg.in/yaml.v3 v3.0.1/go.mod h1:K4uyk7z7BCEPqu6E+C64Yfv1cQ7kz7rIZviUmN+EgEM=\n")} {
				if e := os.WriteFile(filepath.Join(dir, name), data, 0600); e != nil {
					t.Fatal(e)
				}
			}
			if e := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/roombook\n\ngo 1.27.4\n\nrequire github.com/jackc/pgx/v5 v5.13.0\n\nrequire (\n\tgithub.com/jackc/pgpassfile v1.0.0 // indirect\n\tgithub.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect\n\tgithub.com/jackc/puddle/v2 v2.2.3 // indirect\n\tgolang.org/x/sync v0.22.0 // indirect\n\tgolang.org/x/text v0.41.0 // indirect\n)\n"), 0600); e != nil {
				t.Fatal(e)
			}
			for name, source := range fixture.Files {
				if filepath.Base(name) != name || name == "regression_test.go" || name == "go.mod" {
					t.Fatal("invalid implementation fixture file")
				}
				if e := os.WriteFile(filepath.Join(dir, name), []byte(source), 0600); e != nil {
					t.Fatal(e)
				}
			}
			cmd := exec.Command("go", "test", "-race", "-tags", "integration", "-json", "-count=2", "-shuffle=on", "-timeout=15s", ".")
			cmd.Dir = dir
			raw, err := cmd.CombinedOutput()
			events := []struct{ Action, Test, Output string }{}
			for _, line := range bytes.Split(raw, []byte("\n")) {
				if len(line) > 0 && line[0] == '{' {
					var event struct{ Action, Test, Output string }
					if e := json.Unmarshal(line, &event); e != nil {
						t.Fatal(e)
					}
					events = append(events, event)
				}
			}
			failed := 0
			diagnostic := ""
			for _, event := range events {
				if event.Test != "" && event.Action == "skip" {
					t.Fatal("skipped test is not evidence")
				}
				if event.Test != "" && event.Action == "fail" {
					failed++
				}
				diagnostic += event.Output
			}
			for _, name := range []string{"TestDoubleBooking", "TestRollback", "TestCancelAndReuse", "TestCancelledOperation"} {
				count := 0
				for _, event := range events {
					if event.Test == name && (event.Action == "pass" || event.Action == "fail") {
						count++
					}
				}
				if count != 2 {
					t.Fatalf("test %s did not finish twice; got %d", name, count)
				}
			}
			for _, suffix := range []string{} {
				count := 0
				for _, event := range events {
					if event.Test == "TestDoubleBooking/"+suffix && (event.Action == "pass" || event.Action == "fail") {
						count++
					}
				}
				if !fixture.Broken && count != 2 {
					t.Fatalf("missing named boundary case %s", suffix)
				}
			}
			if fixture.Broken {
				if err == nil || failed == 0 {
					t.Fatalf("implementation mutant %s survived; got failures %d want positive", fixture.Name, failed)
				}
				if !strings.Contains(diagnostic, "got") || !strings.Contains(diagnostic, "want") {
					t.Fatal("failure must report got and want")
				}
			} else if err != nil || failed != 0 {
				t.Fatalf("correct implementation rejected: %v %s", err, raw)
			}
		})
	}
}
