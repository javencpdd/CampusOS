import api from "@/shared/api/client";

export type BackupPolicy = {
  revision: string;
  mode: "manual" | "interval" | "daily";
  interval_minutes: number;
  daily_at: string;
  timezone: string;
};
export type BackupManifest = {
  job_id: string;
  created_at: string;
  dump_bytes: number;
  dump_sha256: string;
  postgresql_major: number;
  scope: "database-only";
};
export type DatabaseBackupSnapshot = {
  available: boolean;
  policy: BackupPolicy;
  schedule_paused: boolean;
  status: {
    running: boolean;
    job_id: string;
    last_attempt?: string;
    last_success?: string;
    next_run?: string;
    error_code: string;
    trigger: string;
  };
  latest: BackupManifest | null;
  previous: BackupManifest | null;
};
export const databaseBackupApi = {
  read: () => api.get("/platform/database-backups"),
  update: (policy: BackupPolicy) => api.put("/platform/database-backups/policy", policy),
  run: (revision: string, request_key: string) => api.post("/platform/database-backups/run", { revision, request_key }),
  download: (slot: "latest" | "previous", job_id: string) => api.post("/platform/database-backups/export", { slot, job_id }, { responseType: "blob", timeout: 300000 }),
};
