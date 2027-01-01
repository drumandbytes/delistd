# Getting started, step by step

This guide is for people who have never used a command line or a self-hosted tool. It takes about 15 minutes. If you get stuck, jump to [Troubleshooting](#troubleshooting).

Delistd runs on your own computer and has no server of ours. Where your data goes:

- **Your email provider** (Gmail, etc.): receives the emails Delistd sends and lets it read replies, using your app password.
- **The data brokers**: receive your removal requests, which contain your name and any details you entered. Every broker you email gets them, including those that turn out to hold nothing about you. Opt-out forms and confirmation links also open broker websites.
- **GitHub**: only if you click "update broker list" (or run `delistd update`), and then Delistd downloads a public file. None of your details are sent.
- **Your AI agent**: only if you turn on the [MCP feature](mcp.md).

Nothing goes to the Delistd project, and there is no tracking or telemetry.

## Before you start

You need:

- A computer running macOS, Windows or Linux. Delistd is not a phone app.
- An email address you are happy to send from (Gmail, iCloud, Fastmail and others work). Delistd sends each removal request from it, so brokers' replies land in your inbox.
- Your name and, if you want brokers to find you reliably, your postal address.

You don't need to know how to code.

## Step 1: Decide how emails get sent

Delistd can send the emails for you or hand them to you to send yourself. Pick one now, because it decides what you enter later.

| | Delistd sends them | You send them yourself |
|---|---|---|
| Setup | One extra step: create an app password (below) | Nothing to set up |
| Password given to Delistd | An app password, not your real one | None |
| Effort per broker | None to send; some replies need you | Open, review and send each email by hand |
| Good for | Most people | People who won't give any tool email access |

If you choose "send them yourself", skip ahead to [Step 5](#step-5-run-the-setup-wizard) and pick the **Skip** option on the email page. See [Sending by hand](#sending-by-hand) for how that works.

## Step 2: Get an app password (Gmail)

Delistd does not ask for your Google password. It asks for an **app password**, a separate 16-character password Google generates for one app. It can send and read mail only, you can delete it at any time, and your real Google password stays private.

Delistd does not use "Sign in with Google" (OAuth). Google requires an app review for that, which a self-hosted, open-source tool cannot reasonably pass. An app password is the supported alternative.

1. Go to [myaccount.google.com/security](https://myaccount.google.com/security) and sign in.
2. Find **2-Step Verification**. If it says **Off**, turn it on and follow the prompts (a phone number or authenticator app is fine). App passwords are not available without it.
3. Open [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). If the page says the setting "isn't available for your account", see [Troubleshooting](#troubleshooting).
4. Type a name such as `Delistd` and click **Create**.
5. Google shows a 16-character password in a yellow box, like `abcd efgh ijkl mnop`. Copy it now. Google will not show it again. Spaces don't matter when you paste it into Delistd.

Keep that window open or paste the password somewhere temporary until Step 5.

Using another provider? The [provider table](email-providers.md) lists what each one needs (iCloud and Fastmail also use app passwords; Proton Mail needs its Bridge app).

## Step 3: Download Delistd

Pick the line that matches your computer.

**macOS or Linux with Homebrew** (open the Terminal app and paste these two lines):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, or macOS/Linux without Homebrew:**

1. Open the [Releases page](https://github.com/drumandbytes/delistd/releases/latest).
2. Under **Assets**, download the file for your system:
   - Windows: the file ending in `_windows_amd64.exe` (for example `delistd_<version>_windows_amd64.exe`)
   - Mac with Apple chip (M1 or newer): `_darwin_arm64.tar.gz`
   - Mac with Intel chip: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (or `_arm64` on ARM)
3. Put it somewhere easy to find, such as your Downloads folder. On a Mac or Linux, double-click the `.tar.gz` to unpack it.

Not sure which Mac you have? Apple menu > **About This Mac**: "Chip: Apple M…" means Apple chip, "Processor: Intel" means Intel.

Windows may show a blue "Windows protected your PC" screen the first time because the file is not code-signed. Click **More info**, then **Run anyway**. On a Mac, if it says the app can't be opened, see [Troubleshooting](#troubleshooting).

## Step 4: Start Delistd

**Windows:** double-click the `.exe` you downloaded. A black window opens and your browser opens Delistd. Leave the black window open: closing it stops Delistd.

**macOS (downloaded file):** double-click the unpacked `delistd` file. Terminal opens and your browser opens Delistd. If macOS refuses, see [Troubleshooting](#troubleshooting).

**macOS or Linux with Homebrew:** open the **Terminal** app (press Cmd+Space, type `Terminal`, press Enter), type `delistd` and press Enter.

**Linux (downloaded file):** open a terminal in the folder with the file and run `./delistd`.

If your browser doesn't open by itself, open **<http://localhost:8080>**. This address only works on your own computer. To use a different port, run `delistd serve -p 3000` instead.

## Step 5: Run the setup wizard

The page walks you through three screens.

**1. Welcome.** Click **Get Started**. If you would rather use another language, the picker in the page footer switches the whole interface (35 languages, see [languages.md](languages.md)); the choice is remembered in your browser.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-light.webp" alt="Your Information screen" width="420">
</picture>

**2. Your Information.** Enter your name, email address and, ideally, your address and country. Brokers match requests to records using these, so the more accurate they are, the more records get found. Each company you email receives the fields you fill in, so the optional ones are a trade-off. This stays on your computer. Optional fields (phone, date of birth, former names) help but are not required. The box at the end adds companies that hold work contact details (name, job title, work email and phone). They are skipped unless you tick it, and you can change it later in **Settings**.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-light.webp" alt="Connect Your Email screen with Gmail selected" width="420">
</picture>

**3. Connect Your Email.**

- **Email provider:** choose **Gmail** (or yours). The server settings fill in automatically. Ignore the **Server settings** drop-down.
- **Email address:** your Gmail address.
- **App password:** paste the 16-character code from Step 2.
- Click **Continue**.

To send by hand instead, click **Skip — I'll send the emails myself** under the Continue button and leave the fields empty.

Delistd then offers to send a **test email** to yourself. Click it, check your inbox (and spam folder), and continue. If the test fails, see [Troubleshooting](#troubleshooting).

## Step 6: Send your first requests

1. Open **Brokers** in the top menu and press **Review and send**. Nothing is sent yet.
2. Go through the page. It shows who would get an email, which of your details each letter carries, the letter itself, and how many emails go out now and later. Delistd does not know which companies hold your data: many will answer that they hold nothing, and a sent email cannot be taken back. Every choice recounts the numbers. Tick **Send only my name, email and country** to share as little as possible.
3. Press **Send**. Your first send stops after 10 emails, so you can see what comes back; untick **Start with 10 and stop** to send more. For the rest, press **Review and send** again. Delistd sends up to 450 emails per day (just under Gmail's limit).
4. Leave it be for a few days. **Home** shows what needs you and where your requests stand.

A send goes to the brokers that take requests by email (over 750 with the whole list). The rest only take an opt-out form on their own site; the Brokers page marks them and links the form, and you complete those yourself.

Some brokers answer with a link to click or a form to fill in. Delistd lists these on the **Pipeline** page, so you can see what needs you. [Broker replies](broker-replies.md) explains what each reply type means.

Your country decides the letter. EU and EEA profiles send the GDPR letter, in the language of the broker where a translation exists. The 20 countries with a local-law letter, from the United Kingdom, Brazil and Mexico to Turkey, Saudi Arabia and Singapore, get a letter written for their own law (the UK GDPR letter is in English), and Colorado residents can pick the Colorado Privacy Act letter under **Settings**. [templates.md](templates.md) has the list.

Brokers re-list people over time, so repeat every few weeks. To have Delistd do that automatically, open **Settings > Automation** and install the schedule.

## Sending by hand

With the Skip option chosen, Delistd never sends anything. On the **Brokers** page each broker has an **Email** link showing the ready-to-send message with an **Open in mail app** button. Send it from your normal mail app, then press **Mark sent** so Delistd tracks it. It is slower for 1,400+ brokers, so many people use it for a handful of important ones and let Delistd send the rest.

## Troubleshooting

**"App passwords" page says it isn't available.** Google hides it when 2-Step Verification is off, for accounts in Advanced Protection, and for many work or school (Google Workspace) accounts where the administrator turned it off. Fix: turn on 2-Step Verification, or use a personal Gmail address, or use the Skip option and send by hand.

**The test email fails with "authentication failed" or "username and password not accepted".** The app password was typed wrongly or revoked. Create a new one in Step 2 and paste it again under **Settings**. Use the app password, not your Google password.

**Sending stops with "says the sending limit was reached".** Your email provider capped you for now (a daily limit, or too many login attempts in a row). The settings are fine: do not recreate the app password. Caps usually reset within 24 hours, and Delistd resumes where it stopped the next time it runs. If it keeps happening, lower `daily_send_limit` under your provider's cap.

**The test email never arrives.** Check spam. Then check your Gmail **Sent** folder: if it is there, the send worked.

**macOS: "can't be opened because Apple cannot check it for malicious software".** The file is unsigned. Either right-click it, choose **Open**, then **Open** again, or run this once in Terminal from the folder holding the file:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` doesn't load.** Make sure the black or Terminal window from Step 4 is still open. If another program uses port 8080, run `delistd serve -p 3000` and visit `http://localhost:3000`.

**I closed the window and Delistd stopped.** Start it again as in Step 4. Your settings and history are saved and come back.

**I'd rather not leave a window open.** Use **Settings > Automation** to have your computer run Delistd on a schedule in the background.

Still stuck? [Open an issue](https://github.com/drumandbytes/delistd/issues/new) and say which step failed and what the screen showed. Never paste your app password into an issue.

## What next

- The **Accounts** tab lists where to delete your account on social media, shopping, dating and other services that don't take removal emails: [account-checklist.md](account-checklist.md)
- [security.md](security.md): where your data and passwords are kept, and what Delistd will and won't do with them

- [broker-replies.md](broker-replies.md): what to do with each kind of response
- [multi-profile.md](multi-profile.md): sending for a partner or relative as well
- [commands.md](commands.md): the full command and settings reference for when you want more control
