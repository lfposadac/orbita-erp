# Cookie and local storage policy

Version {{version}} · Effective {{fecha}}

## In short

Órbita **doesn't use cookies**, first-party or third-party, and doesn't use analytics, advertising, tracking pixels or embedded social networks. Fonts are served from the same site, without calling external services.

To work, it stores a few strictly necessary items in your browser or on your phone. Because they are essential for what you ask for (keeping you signed in and remembering your language), they don't require consent, but we explain all of them.

## What is stored

| Name | Where | Purpose | Duration |
| --- | --- | --- | --- |
| `orbita.refresh` | Browser session storage (web) | Keep you signed in when you reload the page. It's a token the server can revoke | Deleted when you close the tab or sign out, and expires after 24 hours without use |
| `orbita.lang` | Browser local storage (web) | Remember the language you chose | Until you delete it |
| `orbita.notice` | Browser local storage (web) | Remember that you've seen the storage notice, so it isn't shown again | Until you delete it |
| `orbita.app.refresh` | Browser session storage (mobile app on the web) | Same as `orbita.refresh` | Same as `orbita.refresh` |
| `orbita.app.lang` | Browser local storage (mobile app on the web) | Remember your language | Until you delete it |
| `orbita.refresh` and `orbita.pref.lang` | Phone's secure keychain (Keychain on iOS, Keystore on Android) | Keep you signed in and remember your language in the mobile app | Until you sign out or uninstall the app |

The 15-minute access token lives only in the app's memory and disappears when you close it.

## Third parties

The providers that host the app (GitHub Pages) and the API (Render) receive your IP address as a normal part of any internet connection and may keep it in their technical logs. Órbita doesn't ask them to set cookies. See the [privacy policy](/legal/privacidad).

## How to delete it

Sign out or close the tab to delete the session. To delete the rest, use your browser's site data option. On your phone, sign out or uninstall the app.

## If this changes

If Órbita ever adds anything that isn't strictly necessary, such as analytics, it will be **off by default**. We'll ask for your permission with **Accept** and **Reject** options shown equally, you'll be able to change your choice at any time from Settings > Privacy, and we'll update this policy before doing so.
