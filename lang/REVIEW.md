# Bengali texts

A speaker of Bengali has checked every text marked as checked. Change `bn.json` and this table together, and mark a text **New** or **Changed** until somebody has checked it.

| English | Bengali | Where | State |
| --- | --- | --- | --- |
| Log Out | লগ আউট | User menu | From PHP |
| Profile | প্রোফাইল | User menu | From PHP, which had it only for the menu and showed "Profile" here |
| Settings | সেটিংস | User menu | New, checked, PHP showed "Settings" |
| Toggle navigation | মেনু খুলুন বা বন্ধ করুন | Menu button on phones, for screen readers | Changed, checked, PHP has "নেভিগেশন টগল করুন" but never used it |
| Skip to content | মূল অংশে যান | A link that shows only for the keyboard. It says "Go to the main part" | New, checked |
| Main menu | প্রধান মেনু | The menu, for screen readers | New, checked |
| Open user menu | ব্যবহারকারীর মেনু খুলুন | User menu, for screen readers | New, checked |
| Enable dark mode | ডার্ক মোড চালু করুন | Theme switch | New, checked |
| Enable light mode | লাইট মোড চালু করুন | Theme switch | New, checked |
| Close | বন্ধ করুন | The cross of an alert, for screen readers | New, checked |
| Previous | পূর্ববর্তী | Page links | New, checked |
| Next | পরবর্তী | Page links | New, checked |
| Showing :from to :to of :total entries | মোট :total টি এন্ট্রির মধ্যে :from থেকে :to পর্যন্ত দেখানো হচ্ছে | Page links. The numbers replace the words with a colon | New, checked |
| Oops… You just found an error page | দুঃখিত… একটি সমস্যা হয়েছে | Error page | New, checked. It says "Sorry… there is a problem" |
| Take me home | হোম পেজে ফিরে যান | Error page | New, checked |
| Bad Request | অনুরোধটি সঠিক নয় | Error 400 | New, checked |
| Unauthorized | সাইন ইন করা প্রয়োজন | Error 401. It says "You need to sign in" | New, checked |
| Forbidden | প্রবেশের অনুমতি নেই | Error 403 | New, checked |
| Not Found | পেজটি পাওয়া যায়নি | Error 404. It says "The page was not found" | New, checked |
| Method Not Allowed | এই ধরনের অনুরোধ এখানে অনুমোদিত নয় | Error 405 | New, checked |
| CSRF token mismatch. | পেজটির মেয়াদ শেষ হয়ে গেছে। পেজটি রিফ্রেশ করে আবার চেষ্টা করুন। | Error 403, when a form was open for too long. It says "The page has expired. Refresh it and try again." | New, checked |
| This link has expired. | এই লিঙ্কের মেয়াদ শেষ হয়ে গেছে। | Error 403, for a link in an email | New, checked |
| Invalid signature. | এই লিঙ্কটি সঠিক নয়। | Error 403, for a link in an email. It says "This link is not correct" | New, checked |
| Content Too Large | পাঠানো ফাইল বা তথ্যের আকার অনেক বড় | Error 413. It says "The file or data you sent is too large" | New, checked |
| Too Many Requests | অল্প সময়ে অনেক বেশি অনুরোধ করা হয়েছে | Error 429 | New, checked |
| Server Error | সার্ভারে সমস্যা হয়েছে | Error 500 | New, checked |
| Service Unavailable | সেবাটি এই মুহূর্তে বন্ধ আছে | Error 503 | New, checked |
| Sign in | সাইন ইন করুন | Sign-in page, title and button | From PHP, not used there. New here |
| Sign in to your account | আপনার অ্যাকাউন্টে সাইন ইন করুন | Sign-in page | New |
| Email address | ইমেইল ঠিকানা | Sign-in pages | New |
| Password | পাসওয়ার্ড | Sign-in pages | From PHP, not used there. New here |
| Remember me on this device | এই ডিভাইসে আমাকে মনে রাখুন | Sign-in page | New |
| Show password | পাসওয়ার্ড দেখান | Button in a password field, for screen readers | New |
| These credentials do not match our records. | এই ইমেইল ও পাসওয়ার্ড আমাদের তথ্যের সাথে মেলে না। | Sign-in page, from Laravel. It says "This email and password do not match our information" | New |
| Too many login attempts. Please try again in :seconds seconds. | অনেকবার চেষ্টা করা হয়েছে। :seconds সেকেন্ড পরে আবার চেষ্টা করুন। | Sign-in page, from Laravel | New |
| The :attribute field is required. | :attribute দেওয়া আবশ্যক। | Every form, from Laravel. The word stands for the name of the field | New |
| The :attribute field must be a valid email address. | :attribute একটি সঠিক ইমেইল ঠিকানা হতে হবে। | Every form, from Laravel | New |
| email | ইমেইল | Name of a field in these messages | New |
| password | পাসওয়ার্ড | Name of a field in these messages | New |
| Forgot password? | পাসওয়ার্ড ভুলে গেছেন? | Link on the sign-in page | New |
| No account yet? | অ্যাকাউন্ট নেই? | Sign-in page, before the next link | New |
| Sign up | নিবন্ধন করুন | Link on the sign-in page | From PHP, not used there. New here |
