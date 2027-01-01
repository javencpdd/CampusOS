package bootstrap_test

import (
	"testing"

	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/migrations/modular"
	"github.com/campusos/CampusOS/tests/fixtures"
)

func TestRetireMemberGrantsWithoutDroppingHistory(t *testing.T) {
	ctx := t.Context()
	pool := fixtures.Pool(t, fixtures.Database(t))
	chain, err := modular.Chain()
	if err != nil || len(chain) < 34 {
		t.Fatal("incomplete migration chain", err)
	}
	if _, err = bootstrap.RunTestChain(ctx, pool, true, chain[:33]); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `WITH p AS (
 INSERT INTO extensions.packages(publisher,plugin,version,capability,sha256,signature,content)
 VALUES ('local','old','1.0.0','integer.transform',repeat('d',64),repeat('e',88),decode('00','hex')) RETURNING id
 ), i AS (
 INSERT INTO extensions.installations(package_id,label,status) SELECT id,'old','enabled' FROM p RETURNING id
 ), g AS (INSERT INTO extensions.permissions(installation_id,scope) SELECT id,'calculator' FROM i)
 INSERT INTO extensions.consents(installation_id,account_id,scope,installation_revision,allowed)
 SELECT id,gen_random_uuid(),'calculator',1,true FROM i;
 INSERT INTO knowledge.answer_permits(user_id,session_id,actor_revision,content_digest,target_id,target_digest,policy_revision)
 VALUES(gen_random_uuid(),gen_random_uuid(),1,decode(repeat('01',32),'hex'),'old',repeat('a',64),1);
 UPDATE inference.policy SET enabled=true,target_id='old',target_digest=repeat('a',64),allow_private=true;
 INSERT INTO inference.runs(permit_id,user_id,policy_revision,target_id,target_digest,private_document,day_utc,
 state,input_bytes,output_tokens,created_at,expires_at,sent_at,finished_at)
 SELECT gen_random_uuid(),gen_random_uuid(),1,'old',repeat('a',64),false,current_date,s,32,32,
 now(),now()+interval '10 seconds',CASE WHEN s<>'reserved' THEN now() END,CASE WHEN s='completed' THEN now() END
 FROM (VALUES ('reserved'),('sending'),('completed')) v(s)`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err = bootstrap.Apply(ctx, pool); err != nil {
			t.Fatal(err)
		}
		var ok bool
		err = pool.QueryRow(ctx, `SELECT (SELECT count(*)=1 FROM extensions.installations WHERE revision=2 AND status='disabled')
     AND (SELECT count(*)=1 FROM extensions.packages)
     AND NOT EXISTS(SELECT FROM extensions.permissions)
     AND NOT EXISTS(SELECT FROM extensions.consents WHERE allowed)
     AND (SELECT count(*)=1 FROM knowledge.answer_permits WHERE revoked_at IS NOT NULL)
     AND NOT EXISTS(SELECT FROM inference.policy WHERE enabled OR allow_private)
     AND (SELECT count(DISTINCT state)=3 FROM inference.runs WHERE state IN ('cancelled','unknown','completed'))`).Scan(&ok)
		if err != nil || !ok {
			t.Fatal("legacy approval survived or history lost", err)
		}
	}
}
