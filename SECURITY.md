<!--
SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)

SPDX-License-Identifier: Apache-2.0
-->


# SECURITY.md

## Security Policy

We take the security of our software and the privacy of our users seriously. This document outlines our policies regarding security updates and the process for reporting vulnerabilities.

---

### Reporting a Vulnerability
**Please do not open a public GitHub issue for security-related reports.** Publicly disclosing a vulnerability makes it easier for attackers to exploit it before we can provide a fix.

If you believe you have found a security vulnerability, please follow these steps:

1. **Submit your report:** Send an email to [ipceicis.security.team@reply.it](mailto:ipceicis.security.team@reply.it) or use the GitHub "Report a vulnerability" feature in the Security tab of this repository.

---

### Vulnerability Report Template
When reporting a vulnerability, please use the following template to ensure a quick and efficient evaluation:

> **Subject:** [Vulnerability Type] - [Brief Description]
>
> **1. Description:** > Provide a clear and concise description of the vulnerability and its potential impact.
>
> **2. Technical Details:**
> * **Affected Component:** (e.g., API endpoint, specific module, CLI tool)
> * **Software Version:** (e.g., v3.1.2)
> * **Environment:** (e.g., Node.js 20.x on Ubuntu 22.04)
>
> **3. Steps to Reproduce (PoC):**
> Detailed steps to reproduce the issue. Please include code snippets, payloads, or links to a repository if applicable.
> 1. Start the application...
> 2. Send a POST request to...
> 3. Observe the unauthorized access...
>
> **4. Impact:**
> Explain what an attacker can achieve (e.g., Remote Code Execution, Data Leakage, Privilege Escalation).
>
> **5. Recommended Fix:** > (Optional) Suggest a fix or a mitigation strategy.
>
> **6. Credits:**
> How would you like to be credited in our security advisories? (Name, Handle, or Anonymous).
>
> **7. Other:**
> Anything that seems to be interesting for the scope.

---

### Our Response Process
Upon receipt of a report, the core maintainers will:
* Acknowledge the receipt of your report within **48 hours** (working days).
* Conduct an internal technical investigation to confirm the vulnerability and assign a CVSS score.
* Provide an estimated timeline for a fix.
* Once the fix is released, we will publish a security advisory and give credit to the reporter (unless you prefer to remain anonymous).

![Response Process](docs/assets/open-source/security-workflow.png)

### Disclosure Policy
We follow a **Coordinated Vulnerability Disclosure** (CVD) policy with a **90-day disclosure window**. We ask that you do not share details of the vulnerability publicly until a fix has been released or the 90-day window has passed, whichever comes first.

---
### Privacy and Data Handling
Upon submitting a security report, we process personal information such as your name, pseudonym, and email address, along with any technical data provided (logs, PoC, or system info). This processing is based on our legitimate interest in maintaining the security and integrity of our software. It is essential for investigating vulnerabilities, coordinating fixes, and ensuring effective communication throughout the response process.

All provided details are kept strictly confidential among the core maintainers during the investigation and development phases. We will not share your personal information with third parties without explicit consent. While we publish a security advisory once a fix is released, we only provide public recognition to the reporter if they wish to be credited; requests for anonymity are honored at any stage of the process.

We retain reports only as long as necessary to ensure the fix is stable and to maintain an audit trail of past vulnerabilities. As a reporter, you maintain full control over your data and may exercise your rights to access, rectify, or request the erasure of your information once the issue is resolved. This includes the right to object to public attribution or to change how you are credited in our records. To exercise these rights, please contact the maintainers through the same communication channel used for the initial report.

### Security Best Practices for Contributors
To maintain the integrity of our codebase, we require all contributors to:
* **Sign their commits** using GPG.
* Avoid including hardcoded credentials, API keys, or secrets in pull requests.