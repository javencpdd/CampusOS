export interface StatusView {
  id: string; revision: number; threadRevision: number; changedAt: string;
  state: string; archived: boolean; actions: string[]; note: string;
}
export interface Verb {
  title: string; explanation: string; terminal?: boolean;
}
