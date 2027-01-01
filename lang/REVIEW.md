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
| Sign in | সাইন ইন করুন | Sign-in page, title and button | From PHP, not used there. New here, checked |
| Sign in to your account | আপনার অ্যাকাউন্টে সাইন ইন করুন | Sign-in page | New, checked |
| Email address | ইমেইল ঠিকানা | Sign-in pages | New, checked |
| Password | পাসওয়ার্ড | Sign-in pages | From PHP, not used there. New here, checked |
| Remember me on this device | এই ডিভাইসে আমাকে মনে রাখুন | Sign-in page | New, checked |
| Show password | পাসওয়ার্ড দেখান | Button in a password field, for screen readers | New, checked |
| These credentials do not match our records. | এই ইমেইল ও পাসওয়ার্ড আমাদের তথ্যের সাথে মেলে না। | Sign-in page, from Laravel. It says "This email and password do not match our information" | New, checked |
| Too many login attempts. Please try again in :seconds seconds. | অনেকবার চেষ্টা করা হয়েছে। :seconds সেকেন্ড পরে আবার চেষ্টা করুন। | Sign-in page, from Laravel | New, checked |
| The :attribute field is required. | :attribute দেওয়া আবশ্যক। | Every form, from Laravel. The word stands for the name of the field | New, checked |
| The :attribute field must be a valid email address. | :attribute একটি সঠিক ইমেইল ঠিকানা হতে হবে। | Every form, from Laravel | New, checked |
| email | ইমেইল | Name of a field in these messages | New, checked |
| password | পাসওয়ার্ড | Name of a field in these messages | New, checked |
| Forgot password? | পাসওয়ার্ড ভুলে গেছেন? | Link on the sign-in page | New, checked |
| No account yet? | অ্যাকাউন্ট নেই? | Sign-in page, before the next link | New, checked |
| Sign up | নিবন্ধন করুন | Link on the sign-in page | From PHP, not used there. New here, checked |
| Create new account | নতুন অ্যাকাউন্ট তৈরি করুন | Register page, title and button | New, checked |
| Name | নাম | Register page | New, checked |
| Confirm password | পাসওয়ার্ড আবার লিখুন | Register page and reset page. It says "Write the password again" | New, checked |
| Already have an account? | আগে থেকেই অ্যাকাউন্ট আছে? | Register page, before the next link | New, checked |
| Enter your email address and we will send you a reset link. | আপনার ইমেইল ঠিকানা লিখুন, আমরা আপনাকে পাসওয়ার্ড রিসেট করার লিঙ্ক পাঠাব। | Forgot password page | New, checked |
| Send reset link | রিসেট লিঙ্ক পাঠান | Forgot password page | New, checked |
| Back to sign in | সাইন ইন পেজে ফিরে যান | Forgot password page and reset page | New, checked |
| If there is an account with this email address, we sent it a reset link. | এই ইমেইল ঠিকানায় কোনো অ্যাকাউন্ট থাকলে, আমরা সেখানে একটি রিসেট লিঙ্ক পাঠিয়েছি। | Forgot password page, after the button | New, checked |
| This reset link has expired or was already used. Ask for a new one. | এই রিসেট লিঙ্কের মেয়াদ শেষ হয়ে গেছে, অথবা লিঙ্কটি আগেই ব্যবহার করা হয়েছে। নতুন একটি লিঙ্ক নিন। | Forgot password page, after an old link | New, checked |
| Reset password | পাসওয়ার্ড রিসেট করুন | Reset page, title and button, and the button in the email | New, checked |
| Set a new password for your account. | আপনার অ্যাকাউন্টের জন্য একটি নতুন পাসওয়ার্ড দিন। | Reset page | New, checked |
| New password | নতুন পাসওয়ার্ড | Reset page | New, checked |
| Your password has been reset. You can sign in now. | আপনার পাসওয়ার্ড রিসেট হয়েছে। এখন সাইন ইন করতে পারেন। | Sign-in page, after the reset | New, checked |
| This password reset token is invalid. | এই রিসেট লিঙ্কটি আর কাজ করে না। | Reset page, from Laravel. It says "This reset link doesn't work any more" | New, checked |
| The :attribute field must be at least :min characters. | :attribute কমপক্ষে :min অক্ষরের হতে হবে। | Every form, from Laravel | New, checked |
| The :attribute field must not be greater than :max characters. | :attribute :max অক্ষরের বেশি হতে পারবে না। | Every form, from Laravel | New, checked |
| The :attribute field confirmation does not match. | :attribute দুইবার একই রকম লেখা হয়নি। | Every form, from Laravel. It says "The password was not written the same twice" | New, checked |
| The :attribute has already been taken. | :attribute আগে থেকেই ব্যবহৃত হচ্ছে। | Every form, from Laravel | New, checked |
| The :attribute field must not be greater than :max bytes. | :attribute খুব বড়, এটি :max বাইটের বেশি হতে পারবে না। | Register page and reset page, from Laravel. It says "The password is too long, it can't be more than 72 bytes" | New, checked |
| name | নাম | Name of a field in these messages | New, checked |
| Reset your password | আপনার পাসওয়ার্ড রিসেট করুন | Email from Laravel, subject and title | New, checked |
| We received a request to reset the password for your :app account. Use the button below to choose a new password. | আপনার :app অ্যাকাউন্টের পাসওয়ার্ড রিসেট করার একটি অনুরোধ আমরা পেয়েছি। নতুন পাসওয়ার্ড দিতে নিচের বাটনে ক্লিক করুন। | Email from Laravel | New, checked |
| This link expires in :minutes minutes. If you didn't ask to reset your password, you can ignore this email. | এই লিঙ্কের মেয়াদ :minutes মিনিট। আপনি পাসওয়ার্ড রিসেট করতে না চেয়ে থাকলে, এই ইমেইলটি উপেক্ষা করতে পারেন। | Email from Laravel | New, checked |
| If the button doesn't work, paste this URL into your browser: | বাটনটি কাজ না করলে, এই লিঙ্কটি আপনার ব্রাউজারে পেস্ট করুন: | Email from Laravel | New, checked |
| All rights reserved. | সর্বস্বত্ব সংরক্ষিত। | Email from Laravel | New, checked |
| Verify your email address | আপনার ইমেইল ঠিকানা নিশ্চিত করুন | Verify page, and the title of the email from Laravel | New, checked |
| Please open the link in our email to :email. If there is no email, send it again. | অনুগ্রহ করে :email ঠিকানায় পাঠানো ইমেইলের লিঙ্কটি খুলুন। ইমেইল না পেলে আবার পাঠান। | Verify page | New, checked |
| Send again | আবার পাঠান | Verify page | New, checked |
| We sent a new link to your email address. | আপনার ইমেইল ঠিকানায় নতুন একটি লিঙ্ক পাঠানো হয়েছে। | Verify page, after the button | New, checked |
| This link has expired or belongs to another account. Send a new one. | এই লিঙ্কের মেয়াদ শেষ হয়ে গেছে, অথবা এটি অন্য অ্যাকাউন্টের। নতুন একটি লিঙ্ক পাঠান। | Verify page, after a wrong link | New, checked |
| Your email address is verified. | আপনার ইমেইল ঠিকানা নিশ্চিত করা হয়েছে। | Page of the app, after the link | New, checked |
| Verify email address | ইমেইল ঠিকানা নিশ্চিত করুন | Button in the email from Laravel | New, checked |
| Use the button below to verify the email address for your :app account. | আপনার :app অ্যাকাউন্টের ইমেইল ঠিকানা নিশ্চিত করতে নিচের বাটনে ক্লিক করুন। | Email from Laravel | New, checked |
| This link expires in :minutes minutes. If you didn't create an account, you can ignore this email. | এই লিঙ্কের মেয়াদ :minutes মিনিট। আপনি কোনো অ্যাকাউন্ট তৈরি না করে থাকলে, এই ইমেইলটি উপেক্ষা করতে পারেন। | Email from Laravel | New, checked |
