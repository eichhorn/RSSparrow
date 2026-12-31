import os, json, secrets, urllib.request, urllib.error
origin=os.environ["RSSPARROW_ORIGIN"]
def call(path, payload=None):
    req=urllib.request.Request(origin+"/api/v1/"+path,None if payload is None else json.dumps(payload).encode(),
        {"Content-Type":"application/json","Origin":origin})
    with urllib.request.urlopen(req,timeout=10) as result:
        return json.load(result)
assert call("public")["setup"]
data=dict(login="first",name="Local Admin",password=secrets.token_urlsafe(24))
assert call("setup",data)["ok"]
assert not call("public")["setup"]
try:
    call("setup",dict(data,login="second"))
except urllib.error.HTTPError as error:
    assert error.code==403
else:
    raise AssertionError("second claim succeeded")
