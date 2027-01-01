"""Small single-user, single-board forum for personal v1 examples. No real data."""
from fixture_access import Denied, Device, allows, identifier, now, require, version
from fixture_files import Workspace


class Forum(Device):
    def __init__(self):
        super().__init__()
        self.storage = Workspace()
        self.profile = {"revision": 0, "displayName": "体验成员", "bio": ""}
        self.posts = {}
        self.publish({"visibility": "members", "title": "周末安排", "body": "开放自习室", "tags": ["校园"]})

    def publish(self, data):
        item = {"id": identifier(), "revision": 1, "kind": "post", "board": self.board, "archived": False,
                "createdAt": now(), "updatedAt": now(), **{k: data[k] for k in ("body", "title", "visibility", "tags")}}
        item.update(excerpt=item["body"][:140], link="/threads/" + item["id"])
        self.posts[item["id"]] = item
        return version(item)

    def apply(self, op, key, path, query, data):
        session = self.session(key, op)
        name = op["operationId"].split(".")[1]
        if name == "deviceAccess":
            return self.rights
        if name == "exchangeToken":
            return self.exchange(data)
        if name == "personalSession":
            return session
        if name == "revokeGrant":
            self.revoked.add(path["grantId"])
            return None
        if name == "forgetDevice":
            self.key = None
            return None

        target = path.get("id")
        return self.execute(session, name, target, data, lambda: self.action(
            session, op["x-owner"], name, target, query, data))

    def action(self, session, owner, name, target, query, data):
        if owner == "assets":
            return self.storage.assets(session, name, target, query, data)
        if owner == "documents":
            return self.storage.document(session, name, target, query, data)
        if name == "personalProfile":
            return self.profile
        if name == "patchProfile":
            require(self.profile["revision"] == data["expectedRevision"], 409)
            self.profile.update({k: v for k, v in data.items() if k in {"bio", "displayName"}})
            self.profile["revision"] += 1
            return {"id": self.member, "revision": self.profile["revision"]}

        board = self.board["id"]
        visible = allows(session, "boards", board)
        if "boardId" in query:
            require(visible and query["boardId"] == board, 404)
        if name == "personalBoards":
            return {"items": [self.board] if visible else []}
        if name == "personalTags":
            tags = {tag for p in self.posts.values() if p["visibility"] == "members" for tag in p["tags"]}
            return {"items": sorted(tags) if visible else []}
        if name == "personalPublish":
            require(session["resources"]["createPosts"], 403)
            require(visible and data["boardId"] == board, 404)
            return self.publish(data)
        if name in {"personalSearch", "personalMine"}:
            matches = []
            for post in self.posts.values():
                if not visible or name == "personalSearch" and post["visibility"] != "members":
                    continue
                if query.get("tag") and query["tag"] not in post["tags"]:
                    continue
                if query.get("q", "") in post["body"] + post["title"]:
                    matches.append({k: v for k, v in post.items() if k != "body"})
            return {"items": matches}
        if name in {"personalCampusPost", "personalOwnPost", "personalEdit"}:
            require(visible, 404)
            post = self.posts[target]
            if name == "personalEdit":
                require(post["revision"] == data["expectedRevision"], 409)
                post.update({k: v for k, v in data.items() if k in {"title", "tags", "body"}})
                post.update(revision=post["revision"] + 1, updatedAt=now(), excerpt=post["body"][:140])
                return version(post)
            require(name != "personalCampusPost" or post["visibility"] == "members", 404)
            return post
        raise Denied(404)
