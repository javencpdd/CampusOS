-- Controlled interruption points for the offline recovery tests only.
-- There are no usable access keys, model endpoints, addresses or file paths.
INSERT INTO identity.recovery_contacts(account_id,address)
SELECT id,'reader@example.invalid' FROM identity.accounts WHERE login='reader' AND kind='user';
INSERT INTO identity.challenges(id,account_id,account_revision,purpose,token_digest,address_digest)
SELECT gen_random_uuid(),id,revision,'reset',decode(repeat('a1',32),'hex'),decode(repeat('b2',32),'hex')
FROM identity.accounts WHERE login='reader' AND kind='user';

INSERT INTO knowledge.document_grants(owner_id,document_id,document_revision,mode)
SELECT id,gen_random_uuid(),1,'text' FROM identity.accounts WHERE login='reader' AND kind='user';
INSERT INTO knowledge.answer_permits(user_id,session_id,actor_revision,content_digest,target_id,target_digest,policy_revision)
SELECT account_id,id,revision,decode(repeat('b2',32),'hex'),'local',repeat('c',64),1
FROM identity.sessions WHERE revoked_at IS NULL LIMIT 1;
UPDATE inference.policy SET enabled=true,target_id='local',target_digest=repeat('c',64),allow_private=true;
INSERT INTO inference.runs(permit_id,user_id,policy_revision,target_id,target_digest,private_document,day_utc,
 state,input_bytes,output_tokens,created_at,expires_at,sent_at,finished_at)
SELECT gen_random_uuid(),gen_random_uuid(),1,'local',repeat('c',64),false,current_date,s,32,32,
 now(),now()+interval '10 seconds',CASE WHEN s<>'reserved' THEN now() END,
 CASE WHEN s='completed' THEN now() END
FROM (VALUES ('reserved'),('sending'),('completed')) v(s);

WITH p AS (
 INSERT INTO extensions.packages(publisher,plugin,version,capability,sha256,signature,content)
 VALUES('fixture','demo','1.0.0','integer.transform',repeat('d',64),repeat('e',88),decode('00','hex')) RETURNING id
), i AS (
 INSERT INTO extensions.installations(package_id,label,status) SELECT id,'测试','enabled' FROM p RETURNING id
), g AS (
 INSERT INTO extensions.permissions(installation_id,scope) SELECT id,'calculator' FROM i
)
INSERT INTO extensions.consents(installation_id,account_id,scope,installation_revision,allowed)
SELECT i.id,gen_random_uuid(),'calculator',1,true FROM i;

INSERT INTO connectors.bindings(protocol,machine_id,machine_digest,collection_id,collection_revision,channel,allow_read)
VALUES('mcp',gen_random_uuid(),repeat('f',64),gen_random_uuid(),1,'',true);
WITH s AS (
 INSERT INTO connectors.subscriptions(endpoint_id,endpoint_digest,collection_id,collection_revision,idempotent)
 VALUES(gen_random_uuid(),repeat('b',64),gen_random_uuid(),1,true) RETURNING *
), d AS (
 INSERT INTO connectors.deliveries(subscription_id,subscription_revision,endpoint_id,endpoint_digest,idempotent,
 event_id,occurred_at,collection_id,collection_revision,material_id,material_revision,state,attempts)
 SELECT id,revision,endpoint_id,endpoint_digest,idempotent,gen_random_uuid(),now(),
 collection_id,collection_revision,gen_random_uuid(),1,v.status,v.n FROM s
 CROSS JOIN (VALUES ('pending',0),('sending',1),('retry',1),('sent',1)) v(status,n)
 RETURNING *
)
INSERT INTO connectors.attempts(delivery_id,generation,finished_at,result,http_status)
SELECT id,1,CASE WHEN state<>'sending' THEN now() END,
 CASE state WHEN 'sent' THEN 'sent' WHEN 'retry' THEN 'status' ELSE '' END,
 CASE state WHEN 'sent' THEN 200 WHEN 'retry' THEN 503 ELSE 0 END
FROM d WHERE attempts>0;
INSERT INTO connectors.mail_queue(id,relay_digest,sealed,state,attempts,expires_at)
SELECT gen_random_uuid(),repeat('e',64),CASE WHEN s<>'accepted' THEN decode(repeat('a1',58),'hex') END,s,n,now()+interval '1 hour'
FROM (VALUES ('queued',0),('queued',1),('sending',1),('accepted',1)) v(s,n);

WITH enqueued AS (
 INSERT INTO events.outbox(name,schema_version,resource_id,resource_version,correlation_id)
 VALUES('knowledge.material.changed',1,gen_random_uuid(),1,gen_random_uuid()) RETURNING event_id
)
INSERT INTO events.deliveries(event_id,consumer,state,generation,attempts,available_at,completed_at)
SELECT event_id,c,s,1,1,now()+interval '1 hour',CASE WHEN s='done' THEN now() END
FROM enqueued CROSS JOIN (VALUES ('connectors','ready'),('knowledge','leased'),('notifications','done')) v(c,s);

-- Admin installations and billing must be independently quarantined.
UPDATE inference.admin_scenes SET enabled=true,provider_id='fixture',model_id='text',
 target_digest=repeat('d',64),approved_by=gen_random_uuid();
INSERT INTO inference.admin_runs(command_id,admin_id,scene_revision,model_id,target_digest,provider_id,scene_id,
 day_utc,state,input_bytes,output_tokens,created_at,expires_at,sent_at)
 SELECT gen_random_uuid(),gen_random_uuid(),1,'text',repeat('d',64),'fixture','admin.manual-draft',
 current_date,s,32,32,now(),now()+interval '15 seconds',CASE WHEN s='sending' THEN now() END
 FROM (VALUES('reserved'),('sending')) v(s);
WITH p AS (
 INSERT INTO extensions.admin_packages(publisher,plugin,version,capability,digest,content)
 VALUES('fixture','queue','1.0.0','moderation.queue-hints',repeat('d',64),decode('00','hex')) RETURNING id
), i AS (
 INSERT INTO extensions.admin_installations(package_id,label,status) SELECT id,'队列','enabled' FROM p RETURNING id,package_id
)
INSERT INTO extensions.admin_approvals(installation_id,grant_epoch,package_id,digest,capability,board_id,approved_by,active)
 SELECT id,1,package_id,repeat('d',64),'moderation.queue-hints',gen_random_uuid(),gen_random_uuid(),true FROM i;

UPDATE identity.personal_policy SET enabled=true,revision=revision+1;
WITH seeded AS (
 INSERT INTO identity.personal_keys(id,account_id,account_revision,account_epoch,policy_epoch,label,digest,suffix,allowed,expires_at)
 SELECT gen_random_uuid(),id,revision,personal_epoch,1,'rehearsal',decode(repeat('c3',32),'hex'),'000001','{}',now()+interval '1 day'
 FROM identity.accounts WHERE login='reader' AND kind='user' RETURNING id,account_id
), grants AS (
 INSERT INTO identity.personal_grants(device_id,client_id,key_revision,allowed)
 SELECT id,gen_random_uuid(),1,'{}' FROM seeded RETURNING id
), issued AS (
 INSERT INTO identity.personal_tokens(id,grant_id,digest,expires_at)
 SELECT gen_random_uuid(),id,decode(repeat('d4',32),'hex'),now()+interval '5 min' FROM grants
)
INSERT INTO identity.personal_downloads(id,account_id,device_id,expires_at)
SELECT gen_random_uuid(),account_id,id,now()+interval '5 min' FROM seeded;
