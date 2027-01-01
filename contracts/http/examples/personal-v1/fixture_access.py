"""Per-device authorization and command receipts for the local v1 fixture."""
from copy import deepcopy
from datetime import datetime, timezone, timedelta
import secrets
import uuid


def identifier():
    return str(uuid.uuid4())


def now(minutes=0):
    return (datetime.now(timezone.utc) + timedelta(minutes=minutes)).isoformat()


def credential(kind):
    return kind + identifier() + "." + secrets.token_urlsafe(32)


def version(item):
    return {"id": item["id"], "revision": item["revision"]}


class Denied(Exception):
    pass


def require(ok, status=400):
    if not ok:
        raise Denied(status)


def allows(session, kind, target):
    group = session["resources"][kind]
    return group["all"] or target in group["ids"]


def normalized(body, rights):
    scopes = body["scopes"]
    require(0 < len(scopes) <= 8 and len(set(scopes)) == len(scopes))
    require(set(scopes) <= set(rights["scopes"]), 403)
    resources = deepcopy(body["resources"])
    require(not resources["createPosts"] or "posts.mine.write" in scopes)
    require(not (resources["createFiles"] or resources["createDocuments"]) or "files.write" in scopes)
    for name, parent in rights["resources"].items():
        child = resources[name]
        if isinstance(parent, bool):
            require(not child or parent, 403)
            continue
        ids = child["ids"]
        require(len(ids) <= 100 and len(ids) == len(set(ids)) and not (ids and child["all"]))
        require(all(uuid.UUID(value).int for value in ids))
        require(parent["all"] or not child["all"] and set(ids) <= set(parent["ids"]), 403)
        child["ids"] = sorted(ids)
    return {"scopes": sorted(scopes), "resources": resources}


class Device:
    def __init__(self):
        self.site, self.member, self.device = identifier(), identifier(), identifier()
        self.key = credential("cosd1_")
        self.tokens, self.grants, self.commands = {}, {}, {}
        self.revoked, self.exchanges = set(), set()
        self.board = {"id": identifier(), "name": "校园生活"}
        self.rights = {
            "scopes": ["posts.campus.read", "posts.mine.read", "posts.mine.write", "files.list",
                       "files.download", "files.write", "profile.read", "profile.write"],
            "resources": {"boards": {"all": False, "ids": [self.board["id"]]},
                          "files": {"all": True, "ids": []}, "documents": {"all": True, "ids": []},
                          "createPosts": True, "createFiles": True, "createDocuments": True},
        }

    def session(self, key, op):
        require(self.key is not None, 401)
        if op["x-credential"] == "device-key":
            require(key == self.key, 401)
            return None
        session = self.tokens.get(key)
        require(session and session["grantId"] not in self.revoked and session["expiresAt"] > now(), 401)
        scope = op["x-permission"]
        if scope == "personal.discover":
            require(set(session["scopes"]) & {"posts.campus.read", "posts.mine.write"}, 403)
        elif scope != "personal.session":
            require(scope in session["scopes"], 403)
        return session

    def exchange(self, body):
        grant, command = body["grantId"], body["commandId"]
        require(uuid.UUID(grant).int and uuid.UUID(command).int)
        access = normalized(body, self.rights)
        require(grant not in self.revoked and command not in self.exchanges, 409)
        require(grant not in self.grants or self.grants[grant] == access, 409)
        self.grants[grant] = access
        self.exchanges.add(command)
        token, expires = credential("cosa1_"), now(5)
        self.tokens[token] = dict(access, grantId=grant, version="v1", expiresAt=expires,
                                  siteId=self.site, accountId=self.member, deviceId=self.device)
        return {"accessToken": token, "expiresAt": expires}

    def execute(self, session, name, target, data, operation):
        # The caller checks the active token and action even on replay.
        if not isinstance(data, dict) or "commandId" not in data:
            return operation()
        require(uuid.UUID(data["commandId"]).int)
        key = (session["grantId"], name, data["commandId"])
        if key in self.commands:
            prior, result = self.commands[key]
            require(prior == (target, data), 409)
            return deepcopy(result)
        result = operation()
        self.commands[key] = deepcopy(((target, data), result))
        return result
