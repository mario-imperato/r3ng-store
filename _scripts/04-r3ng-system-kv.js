print(new Date() + " #################### - 04-r3ng-system-kv.js")

const collectionName = "r3ng_system"


// Root level packages.
db[collectionName].insertOne(
    {
        "scope": "root",
        "_bid": "theme",
        "_et": "kv",
        "category": "admin-app-general",
        "description": "Aspetto UI di amministrazione",
        "inherit": false
        ,"properties": [
            { "key": "theme", "value": "pi", "order": 0, "kind": "string" },
        ],
        "sys_info": {
            "created_at": new Date(),
            "status": "active",
            "modified_at": new Date()
        }
    });

db[collectionName].insertOne(
    {
        "scope": "root",
        "_bid": "apps",
        "_et": "kv",
        "category": "admin-app-general",
        "description": "Apps disponibili",
        "inherit": false
        ,"properties": [
            { "key": "app-home", "sys_name": "r3ng-fe-admin-home", "status": "active",   "name": "Home",  "description": "description of Home", "icon": "home", "value": "/ui-admin/{0}/{1}/{2}/{3}/app-home", "order": 0, "kind": "string" },
            { "key": "app-cms", "sys_name": "r3ng-fe-admin-cms", "status": "active",   "name": "CMS",  "description": "description of CMS", "icon": "topic", "value": "/ui-admin/{0}/{1}/{2}/{3}/app-cms", "order": 0, "kind": "string" }
        ],
        "sys_info": {
            "created_at": new Date(),
            "status": "active",
            "modified_at": new Date()
        }
    });

// Override for CVF
db[collectionName].insertOne(
    {
        "scope": "root/cvf",
        "_bid": "theme",
        "_et": "kv",
        "category": "admin-app-general",
        "description": "Aspetto UI di amministrazione",
        "inherit": false
        ,"properties": [
            { "key": "theme", "value": "pi", "order": 0, "kind": "string" },
        ],
        "sys_info": {
            "created_at": new Date(),
            "status": "active",
            "modified_at": new Date()
        }
    });

db[collectionName].insertOne(
    {
        "scope": "root/cvf",
        "_bid": "card-tag",
        "_et": "kv",
        "category": "sys-general",
        "description": "Lista Tag Schede CMS",
        "inherit": false
        ,"properties": [
            { "key": "Avviso", "value": "Avviso,#f5a623,#1a1a1a", "order": 0, "kind": "string" },
            { "key": "Circolo", "value": "Circolo,#556270,#ffffff", "order": 0, "kind": "string" },
            { "key": "Comunicato", "value": "Comunicato,#6a4c93,#ffffff", "order": 0, "kind": "string" },
            { "key": "Notizie", "value": "Notizie,#c7691f,#ffffff", "order": 0, "kind": "string" },
            { "key": "Regata", "value": "Regata,#1f5fae,#ffffff", "order": 0, "kind": "string" },
            { "key": "Servizi", "value": "Servizi,#5b6b7a,#ffffff", "order": 0, "kind": "string" },
            { "key": "Stampa", "value": "Stampa,#a23b72,#ffffff", "order": 0, "kind": "string" },
            { "key": "Veleggiata", "value": "Veleggiata,#0f8a7d,#ffffff", "order": 0, "kind": "string" },
        ],
        "sys_info": {
            "created_at": new Date(),
            "status": "active",
            "modified_at": new Date()
        }
    });

db[collectionName].insertOne(
    {
        "scope": "root/cvf",
        "_bid": "card-group",
        "_et": "kv",
        "category": "sys-general",
        "description": "Lista Gruppi Card",
        "inherit": false
        ,"properties": [
            { "key": "home-activity", "value": "Sezione attività pagina Home", "order": 0, "kind": "string" },
            { "key": "activity", "value": "Attivita'", "order": 0, "kind": "string" },
            { "key": "home-articles", "value": "Sezione Notizie pagina Home", "order": 0, "kind": "string" },
            { "key": "articles", "value": "Notizie", "order": 0, "kind": "string" },
            { "key": "home-videos", "value": "Sezione video pagina Home", "order": 0, "kind": "string" },
        ],
        "sys_info": {
            "created_at": new Date(),
            "status": "active",
            "modified_at": new Date()
        }
    });

db[collectionName].insertOne(
    {
        "scope": "root/cvf",
        "_bid": "card-profile",
        "_et": "kv",
        "category": "sys-general",
        "description": "Lista profili Card",
        "inherit": false
        ,"properties": [
            { "key": "carousel", "value": "Carousel", "order": 0, "kind": "string" },
            { "key": "general", "value": "Generale", "order": 0, "kind": "string" },
            { "key": "link-card", "value": "Link Card", "order": 0, "kind": "string" },
            { "key": "organization", "value": "Organization", "order": 0, "kind": "string" },
            { "key": "video", "value": "video", "order": 0, "kind": "string" },
        ],
        "sys_info": {
            "created_at": new Date(),
            "status": "active",
            "modified_at": new Date()
        }
    });

db[collectionName].insertOne(
    {
        "scope": "root/cvf",
        "_bid": "page-route",
        "_et": "kv",
        "category": "sys-general",
        "description": "Lista Rotte Pagine",
        "inherit": false
        ,"properties": [
            { "key": "/card-list", "value": "Notizie", "order": 0, "kind": "string" }
        ],
        "sys_info": {
            "created_at": new Date(),
            "status": "active",
            "modified_at": new Date()
        }
    });