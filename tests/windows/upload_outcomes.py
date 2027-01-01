"""Inject failed delivery and cancellation replies. No uploads are persisted."""
import hashlib

from layout import require
from site_session import verify_session
from fixture import Denied, Forum, identifier


class InterruptedUploads(Forum):
    cancellation = [409, 503, 204, 409]

    def __init__(self):
        super().__init__()
        self.requests = []
        self.reservations = []
        self.ticket = identifier()
        self.body = "保持同一份原文".encode()

    def apply(self, op, key, path, query, data):
        if op["x-owner"] != "assets":
            return super().apply(op, key, path, query, data)
        self.session(key, op)
        name, target = op["operationId"].split(".")[1], path.get("id")
        self.requests.append(name)
        if name == "personalReserve":
            if (data["purpose"] != "new-document" or data["size"] != len(self.body)
                    or data["sha256"] != hashlib.sha256(self.body).hexdigest()):
                raise Denied(400)
            if len(self.reservations) == 3:
                self.ticket = identifier()
            self.reservations.append(data)
            return {"id": self.ticket, "revision": 1}
        if target != self.ticket:
            raise Denied(404)
        if name == "personalUpload" and data == self.body:
            raise Denied(503)
        if name == "personalCancel":
            code = self.cancellation[len(self.reservations) - 1]
            if code == 204:
                return None
            raise Denied(code)
        raise Denied(403)


def upload_check(command):
    forum = InterruptedUploads()
    verify_session(command, {"deviceAccess", "exchangeToken", "personalSession", "personalReserve", "personalCancel",
                             "forgetDevice"}, forum, errors=[503, 409, 503, 503, 503, 503, 409])
    require(forum.requests == ["personalReserve", "personalUpload", "personalCancel"] * 4,
            "Unexpected automatic transfer or missing cleanup")
    first, second, third, fourth = forum.reservations
    require(first == second == third and first["commandId"] != fourth["commandId"]
            and {**fourth, "commandId": first["commandId"]} == first, "Reservation changed before release")
    print("Upload outcomes passed: only acknowledged release replaced the reservation.", flush=True)
