# Bengali texts to check

A speaker of Bengali should check every text marked **new** or **changed**. Correct `bn.json` and this table together.

| English | Bengali | Where | State |
| --- | --- | --- | --- |
| Log Out | লগ আউট | User menu | From PHP |
| Profile | প্রোফাইল | User menu | From PHP, which had it only for the menu and showed "Profile" here |
| Settings | সেটিংস | User menu | **New**, PHP showed "Settings" |
| Toggle navigation | মেনু খুলুন বা বন্ধ করুন | Menu button on phones, for screen readers | **Changed**, PHP has "নেভিগেশন টগল করুন" but never used it |
| Skip to content | মূল অংশে যান | A link that shows only for the keyboard. It says "Go to the main part" | **New** |
| Main menu | প্রধান মেনু | The menu, for screen readers | **New** |
| Open user menu | ব্যবহারকারীর মেনু খুলুন | User menu, for screen readers | **New** |
| Enable dark mode | ডার্ক মোড চালু করুন | Theme switch | **New** |
| Enable light mode | লাইট মোড চালু করুন | Theme switch | **New** |
| Close | বন্ধ করুন | The cross of an alert, for screen readers | **New** |
| Previous | পূর্ববর্তী | Page links | **New** |
| Next | পরবর্তী | Page links | **New** |
| Showing :from to :to of :total entries | মোট :total টি এন্ট্রির মধ্যে :from থেকে :to পর্যন্ত দেখানো হচ্ছে | Page links. The numbers replace the words with a colon | **New** |
| Oops… You just found an error page | দুঃখিত… একটি সমস্যা হয়েছে | Error page | **New**. It says "Sorry… there is a problem" |
| Take me home | হোম পেজে ফিরে যান | Error page | **New** |
| Bad Request | অনুরোধটি সঠিক নয় | Error 400 | **New** |
| Unauthorized | সাইন ইন করা প্রয়োজন | Error 401. It says "You need to sign in" | **New** |
| Forbidden | প্রবেশের অনুমতি নেই | Error 403 | **New** |
| Not Found | পেজটি পাওয়া যায়নি | Error 404. It says "The page was not found" | **New** |
| Method Not Allowed | এই ধরনের অনুরোধ এখানে অনুমোদিত নয় | Error 405 | **New** |
| CSRF token mismatch. | পেজটির মেয়াদ শেষ হয়ে গেছে। পেজটি রিফ্রেশ করে আবার চেষ্টা করুন। | Error 403, when a form was open for too long. It says "The page has expired. Refresh it and try again." | **New** |
| This link has expired. | এই লিঙ্কের মেয়াদ শেষ হয়ে গেছে। | Error 403, for a link in an email | **New** |
| Invalid signature. | এই লিঙ্কটি সঠিক নয়। | Error 403, for a link in an email. It says "This link is not correct" | **New** |
| Content Too Large | পাঠানো ফাইল বা তথ্যের আকার অনেক বড় | Error 413. It says "The file or data you sent is too large" | **New** |
| Too Many Requests | অল্প সময়ে অনেক বেশি অনুরোধ করা হয়েছে | Error 429 | **New** |
| Server Error | সার্ভারে সমস্যা হয়েছে | Error 500 | **New** |
| Service Unavailable | সেবাটি এই মুহূর্তে বন্ধ আছে | Error 503 | **New** |
