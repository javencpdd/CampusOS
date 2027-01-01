"""Small in-memory file store for personal API examples. No host filesystem access."""
import hashlib

from fixture_access import allows, identifier, now, require, version


class Workspace:
    def __init__(self):
        self.files, self.documents, self.slots, self.creators = {}, {}, {}, {}

    def document_allowed(self, session, target):
        return allows(session, "documents", target) or (
            session["resources"]["createDocuments"] and self.creators.get(target) == session["grantId"])

    def file_allowed(self, session, target):
        slot = self.slots[target]
        return allows(session, "files", target) or (
            session["resources"]["createFiles"] and slot["grant"] == session["grantId"]
            and slot["purpose"] == "file")

    def reserve(self, session, data):
        purpose = data["purpose"]
        destination = data.get("documentId", "")
        require(0 < data["size"] <= 8 << 20 and len(data["sha256"]) == 64)
        if purpose == "version":
            require(destination)
            require(destination in self.documents and self.document_allowed(session, destination), 404)
        else:
            require(purpose in {"file", "new-document"} and not destination)
            require(session["resources"]["createFiles" if purpose == "file" else "createDocuments"], 403)
        ref = {"id": identifier(), "revision": 1}
        self.slots[ref["id"]] = dict(data, grant=session["grantId"], cancelled=False, bound=False)
        return ref

    def assets(self, session, name, target, query, data):
        if name == "personalReserve":
            return self.reserve(session, data)
        if name == "personalFiles":
            return {"items": [item[0] for key, item in self.files.items() if self.file_allowed(session, key)]}
        if name in {"personalCancel", "personalUpload"}:
            slot = self.slots[target]
            require(slot["grant"] == session["grantId"], 404)
            if name == "personalCancel":
                require(target not in self.files, 409)
                slot["cancelled"] = True
                return None
            require(not slot["cancelled"], 409)
            require(slot["size"] == len(data) and slot["sha256"] == hashlib.sha256(data).hexdigest())
            if target in self.files:
                return version(self.files[target][0])
            info = {"id": target, "revision": 2, "mediaType": "text/plain", "name": slot["name"],
                    "size": len(data), "createdAt": now()}
            self.files[target] = (info, data)
            return version(info)
        require(self.file_allowed(session, target), 404)
        item, body = self.files[target]
        if name == "personalDownload":
            require(query["revision"] == str(item["revision"]), 409)
            return body
        return item

    def bind(self, session, file, destination):
        source, body = self.files[file["id"]]
        slot = self.slots[file["id"]]
        if "files.download" not in session["scopes"] or not allows(session, "files", file["id"]):
            require(slot["grant"] == session["grantId"], 404)
            if destination is None:
                require(slot["purpose"] == "new-document", 404)
                require(not slot["bound"], 409)
            else:
                require(slot["purpose"] == "version" and slot["documentId"] == destination, 404)
        require(source["revision"] == file["revision"], 409)
        if destination is None:
            slot["bound"] = True
        return source, body

    def document(self, session, name, target, query, data):
        if name == "personalList":
            return {"items": [item[0] for key, item in self.documents.items() if self.document_allowed(session, key)]}
        if name == "personalCreate":
            require(session["resources"]["createDocuments"], 403)
            item = {"id": identifier(), "revision": 1, "title": data["title"], "createdAt": now(), "updatedAt": now()}
            number = 1
        else:
            require(self.document_allowed(session, target), 404)
            item, body = self.documents[target]
            if name == "personalDetail":
                return item
            if name == "personalContent":
                require(query["revision"] == str(item["revision"]), 409)
                return body
            require(item["revision"] == data["expectedRevision"], 409)
            # Changes become visible only after validating the referenced upload.
            item = dict(item, revision=item["revision"] + 1, updatedAt=now())
            if name == "personalRename":
                item["title"] = data["title"]
                self.documents[target] = (item, body)
                return version(item)
            number = item["current"]["number"] + 1
        source, body = self.bind(session, data["file"], target)
        item["current"] = {k: source[k] for k in ("mediaType", "size", "name", "createdAt")}
        item["current"]["number"] = number
        self.documents[item["id"]] = (item, body)
        if target is None:
            self.creators[item["id"]] = session["grantId"]
        return version(item)
