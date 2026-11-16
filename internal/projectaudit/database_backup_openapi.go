package projectaudit

func databaseBackupProfile(operation string) (operationProfile, bool) {
	p := operationProfile{NoBody: true, ResponseSchema: "DatabaseBackupSnapshot", AdditionalErrors: []string{"400", "401", "403", "409", "503"}}
	switch operation {
	case "http.platform.database_backup.read":
	case "http.platform.database_backup.update":
		p.NoBody, p.RequestSchema = false, "DatabaseBackupPolicy"
	case "http.platform.database_backup.run":
		p.NoBody, p.RequestSchema = false, "DatabaseBackupRun"
	case "http.platform.database_backup.export":
		p.NoBody, p.RequestSchema, p.ResponseSchema, p.ResponseContentType = false, "DatabaseBackupExport", "", "application/x-tar"
	default:
		return operationProfile{}, false
	}
	return p, true
}
func databaseBackupOpenAPISchemas() string {
	return `    DatabaseBackupPolicy:
      type: object
      additionalProperties: false
      required: [revision, mode, interval_minutes, daily_at, timezone]
      properties:
        revision: {type: string, pattern: '^(initial|[0-9a-f]{32})$'}
        mode: {type: string, enum: [manual, interval, daily], default: manual}
        interval_minutes: {type: integer, minimum: 60, maximum: 10080, default: 1440}
        daily_at: {type: string, pattern: '^([01][0-9]|2[0-3]):[0-5][0-9]$', default: '02:00'}
        timezone: {type: string, maxLength: 80, default: Asia/Shanghai}
    DatabaseBackupRun:
      type: object
      additionalProperties: false
      required: [revision, request_key]
      properties:
        revision: {type: string, pattern: '^(initial|[0-9a-f]{32})$'}
        request_key: {type: string, pattern: '^[0-9a-f]{32}$', description: 'Retry key for the most recently accepted manual job.'}
    DatabaseBackupExport:
      type: object
      additionalProperties: false
      required: [slot, job_id]
      properties:
        slot: {type: string, enum: [latest, previous]}
        job_id: {type: string, pattern: '^[0-9a-f]{32}$'}
    DatabaseBackupSnapshot:
      type: object
      additionalProperties: false
      required: [available, policy, status, latest, previous, schedule_paused]
      properties:
        available: {type: boolean}
        schedule_paused: {type: boolean}
        policy: {$ref: '#/components/schemas/DatabaseBackupPolicy'}
        status: {$ref: '#/components/schemas/DatabaseBackupStatus'}
        latest: {allOf: [{$ref: '#/components/schemas/DatabaseBackupManifest'}], nullable: true}
        previous: {allOf: [{$ref: '#/components/schemas/DatabaseBackupManifest'}], nullable: true}
    DatabaseBackupStatus:
      type: object
      additionalProperties: false
      required: [running, job_id, error_code, trigger, policy_revision]
      properties:
        running: {type: boolean}
        job_id: {type: string, maxLength: 32}
        policy_revision: {type: string, maxLength: 32}
        last_attempt: {type: string, format: date-time}
        last_success: {type: string, format: date-time}
        next_run: {type: string, format: date-time}
        error_code: {type: string, enum: ['', interrupted, backup_failed, authorization_changed, approval_required, publication_unconfirmed, start_failed]}
        trigger: {type: string, enum: ['', manual, scheduled]}
    DatabaseBackupManifest:
      type: object
      additionalProperties: false
      required: [contract, job_id, created_at, dump_sha256, dump_bytes, schema_sha256, postgresql_major, scope]
      properties:
        contract: {type: string, enum: ['campusos.database-backup/v1']}
        job_id: {type: string, pattern: '^[0-9a-f]{32}$'}
        created_at: {type: string, format: date-time}
        dump_sha256: {type: string, pattern: '^[0-9a-f]{64}$'}
        dump_bytes: {type: integer, format: int64, minimum: 1, maximum: 8589934592}
        schema_sha256: {type: string, pattern: '^[0-9a-f]{64}$'}
        postgresql_major: {type: integer, minimum: 14}
        scope: {type: string, enum: [database-only]}
`
}
