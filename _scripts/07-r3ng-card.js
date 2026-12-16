print(new Date() + " #################### - 07-r3ng-card.js")

const collectionName = "r3ng_card"
db[collectionName].insertOne(
    {
//      _id: '',
        _bid: 'TSTCRD000000001',
        _et: 'card',
        domain: 'cvf',
        site: 'cvfonline',
        sys_title: 'Il Circolo Velico di Fiumicino',
        tag: 'Il Circolo',
        profile: 'carousel',
//      ref_date: '2026-12-13',
//      groups: [],
//      link: { caption: '', mode: '', page_bid: '', url: '#' },
        content: [
            {
                lang: 'it',
                title: 'Il Circolo Velico di Fiumicino',
//              sub_title: '',
                excerpt:
                    'Associazione sportiva senza fini di lucro, basata sulla solidarietà e sullo sviluppo delle attività veliche.',
                text: '',
            },
        ],
//      attachments: [],
        pictures: [
            {
//             caption: '',
//              info: '',
                ct: 'image/webp',
                url: 'https://r3ng-cvf.s3.eu-north-1.amazonaws.com/cvfonline/ref-race-tregolfi.webp',
//              role: '',
//              file_set_id: '',
//              num_variants: 0,
            },
        ],
//      gallery: [],
        see_also: [{ caption: 'Scopri il Circolo', mode: '', page_bid: '', url: '#' }],
//      yt_videos: [],
        sys_info: { status: 'enabled' },
    },
);

