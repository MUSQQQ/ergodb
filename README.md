# ErgoDB

Document oriented NoSQL databse engine created for my Bachelors Thesis.
The goal of it originally was just for me to get to know better the world of data storing. And to create a project in Go that would be more serious than just a simple REST API.
Feel free to check it out, comment on my dumb choices in the app logic and maybe offer some solutions. Who knows, maybe someday this project could be considered a viable choice for someone who wants Go-based NoSQL DB engine.

## What's there so far

### Running the engine
To run the engine it's best to just use docker. To simplify it you can also just use the `make run-local` command from the Makefile. Implemented soultion uses Alpine as the OS with few additional C libraries but I'm sure anything will work.

### Connecting to the engine
The engine runs a TCP server with port configured via ENVs. Any TCP client app will be fine to connect to it.

### Command syntax
All commands consist of 2 key words and optional or required parameters. Parameters are always passed inside a stringified JSON object. It's terrible, I know. Change is currently at WIP stage.
```
>>hello ergo
Hello! ErgoDB is up and running.
>>create group `{"name":"github"}`
group created
>>get groups
{
  "github":{
    "name":"github",
    "indexes":{},
    "schema":null
    }
}
```
There are 18 command implemented so far:
- login user `{"login":"___","password":"___"}`
- create user `{"login":"___","password":"___","permission_level":"___"}`
- get users
- delete user `{"login":"___"}`
- create group `{"name":"___"}`
- get groups
- get group `{"name":"___"}`
- delete group `{"name":"___"}`
- insert entry `{"group":"___","entry":{"field1":"___","field2":"___",...}}`
- insert entries `{"group":"___","entries":[{"field1":"___",...},{"field1":"___",...}]}`
- get entries `{"group":"___","filters":{"field1":"___","field2":{"value":["_","_"],"sign":["_","_"],"logic":"or"}}}` - can be called without filters
- get entry `{"group":"___","id":"___"}`
- delete entries `{"group":"___","filters":{"field1":"___","field2":{"value":["_","_"],"sign":["_","_"],"logic":"or"}}}`
- update entry `{"group":"___","id":"___","entry":{"field1":"new or old value of field1","filed2":"new or old value of field2",...}}`
- create index `{"group":"___","field":"___"}`
- delete index `{"group":"___","fied":"___"}`
- create backup `{"group":"___"}` - can be called without any params and then it will create a backup of a whole DB
- hello ergo - PING type healthcheck