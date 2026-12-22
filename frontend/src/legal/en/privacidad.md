# Personal data processing policy and privacy notice

Version {{version}} · Effective {{fecha}}

This policy explains what personal data Órbita processes, why, who it is shared with and how you can exercise your rights. It is governed by Colombian Law 1581 of 2012 and Decree 1074 of 2015 and, for visitors from the European Economic Area, by the General Data Protection Regulation (GDPR). The Spanish version prevails if the two differ.

## 1. Data controller

| | |
| --- | --- |
| Controller | {{responsable}} (individual) |
| Domicile | {{ciudad}} |
| Address | {{direccion}} |
| Email | {{correo}} |
| Phone | {{telefono}} |

The controller handles inquiries and complaints directly (section 7).

## 2. Scope

This policy covers the public Órbita demo (web app, mobile app and API) and any installation run by the controller. If a company installs Órbita on its own servers, that company is responsible for the data it processes there.

## 3. Two different roles

- **Your account data** (your name, email and company, plus the security records of your sign-ins): Órbita's controller decides on them and is the **controller**.
- **Data your company records** (its customers, contacts, deals, quotes and invoices): your company decides on them and is the controller. Órbita processes them only on your company's behalf and instructions, as a **processor**. If you are a customer of a company that uses Órbita, contact that company first.

## 4. What we process and why

| Data | Purpose | Basis |
| --- | --- | --- |
| Name, email, company name and role | Create and maintain your account, identify you to your team | Your authorization and performance of the service |
| Password | Sign in. Only its hash (bcrypt) is stored, never the password | Performance of the service |
| Two-step verification secret and recovery codes | Protect your account if you turn on two-step verification. The secret is stored encrypted and the codes as hashes | Performance of the service |
| IP address, browser, date and result of sign-ins and sensitive actions | Security: detect unauthorized access, investigate incidents and keep the audit log | Legitimate interest in the security of the service and the duty to protect data |
| Consent records (which version you accepted, when and from which IP) | Prove your authorization, as the law requires | Legal obligation |
| Language preference | Show Órbita in your language. Stored in your browser or phone, not on the server | Needed for the feature you ask for |

We do **not** sell or rent data, use it for advertising or build profiles, and we do **not** use analytics, pixels or third-party cookies. We don't ask for sensitive data either: if you were ever asked, answering would be optional. Please don't type sensitive data (health, ethnic origin, beliefs, data about children) into free-text fields such as notes.

**Public demo.** The demo account is shared and its data is fictitious. It is deleted and recreated every time the server starts. Don't enter real data in it. To know whether the demo is being used, we count how many times it is opened each day and by how many different people. To avoid counting the same person twice we use a fingerprint of their IP that can't be reversed and is deleted at the end of the day; only the totals are kept, without IPs or cookies.

**AI assistant.** It is optional and each company configures it. If your company turns it on, questions and the business data needed to answer them are sent to the AI provider it chooses. It is off in the public demo.

## 5. Minors

Órbita is a service for businesses and is not aimed at people under 18. We don't knowingly collect their data.

## 6. Your rights

As a data subject you can:

1. Know, update and correct your data.
2. Ask for proof of the authorization you gave.
3. Know how your data has been used.
4. Withdraw your authorization and ask for your data to be deleted, unless there is a legal or contractual duty to keep it.
5. Access your data free of charge, at least once a month and whenever this policy changes substantially.
6. File a complaint with Colombia's Superintendence of Industry and Commerce (SIC), after first going through the inquiry or complaint process with the controller.

If you are in the European Economic Area, you can also ask for data portability, object to processing, ask for its restriction and complain to your data protection authority.

## 7. How to exercise them

**In the app**, under Settings > Privacy:

- Download all your data in a file (access and portability).
- If you own the company: download all of its data or delete it completely.
- Admins can delete a user from their company.

**By email** to {{correo}}, giving your name, your account email, what you're asking for and, for a complaint, the facts and any supporting documents.

- **Inquiries**: we answer within 10 business days at most. If that's not possible, we'll tell you why and answer within the following 5 business days.
- **Complaints** (correction, update, deletion or non-compliance): we answer within 15 business days at most, extendable by 8 more business days with notice. If a complaint is incomplete, we'll ask you to complete it within 5 days. If 2 months pass without a reply from you, it will be considered withdrawn.

To protect your data, we may verify your identity before answering.

## 8. Who else processes the data

We use these providers as processors. Their servers are in the United States, which means an international transfer of data:

| Provider | Purpose | Data |
| --- | --- | --- |
| GitHub (GitHub Pages) | Host the web app | IP address and technical visit data, in the provider's logs |
| Render | API server and database (Virginia region, USA) | All the data in section 4 |
| AI provider chosen by your company | Only if your company turns on the assistant | Questions and the business data needed to answer them |

We require each provider to apply security and confidentiality conditions in line with this policy. There are no other recipients. We would only hand over data to an authority that requests it in the exercise of its legal duties.

## 9. Security

We apply reasonable technical and organizational measures: encrypted connections (HTTPS), passwords stored with bcrypt, secrets encrypted with AES-256-GCM, two-step verification, short sessions that renew and can be revoked, isolation between companies, an audit log that can't be modified, and dependency reviews. No system is infallible. If an incident affects your data, we'll notify you and the SIC as the law requires.

## 10. How long we keep it

| Data | Period |
| --- | --- |
| Account data | While the account exists. Deleting the account removes it from the database immediately |
| Security and audit log | Up to 2 years, then deleted automatically. In the public demo it is deleted on every restart |
| Sessions | Deleted one day after they expire |
| Consent records | While the account exists |

Backups, when they exist, are overwritten in their normal cycle of 30 days at most.

## 11. Storage in your browser

Órbita doesn't use cookies. It only stores in your browser what it needs to keep you signed in and remember your language. Details are in the [cookie and storage policy](/legal/cookies).

## 12. Changes and effective date

This policy is effective from {{fecha}}. The database will remain in use while the service is provided. If we change this policy substantially, we'll let you know before the change applies and the app will ask you to accept the new version.
