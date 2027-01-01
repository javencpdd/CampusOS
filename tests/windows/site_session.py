"""Ephemeral loopback forum, independent HTTP observations and no content writes."""
from copy import deepcopy
from threading import Thread
import json
import subprocess
import sys

from layout import ROOT, require

sys.path.insert(0, str(ROOT / "contracts/http/examples/personal-v1"))
from mock_site import Handler, Site


class ObservedHandler(Handler):
    def send_response(self, code, message=None):
        self.server.responses.append(code)
        super().send_response(code, message)


def verify_session(command, expected, forum=None, errors=(), *, capture=False):
    with Site() as site:
        site.RequestHandlerClass = ObservedHandler
        site.responses = []
        if forum is not None:
            site.forum = forum
        forum = site.forum
        before = deepcopy((forum.posts, forum.profile, vars(forum.storage)))
        fixture = json.dumps({"origin": site.origin, "key": forum.key}).encode()
        thread = Thread(target=site.serve_forever, kwargs={"poll_interval": .05}, daemon=True)
        thread.start()
        try:
            result = subprocess.run(command, input=fixture, timeout=150, check=True,
                                    stdout=subprocess.PIPE if capture else None)
        finally:
            site.shutdown()
            thread.join()
        require(not site.failed and forum.key is None, "Failed forum call or device still linked")
        require([status for status in site.responses if not 200 <= status < 300] == list(errors),
                "Unexpected forum error")
        require({op.split(".")[1] for op in site.seen} == set(expected), "Unexpected forum operations")
        require((forum.posts, forum.profile, vars(forum.storage)) == before,
                "Client changed forum data")
        return result.stdout
