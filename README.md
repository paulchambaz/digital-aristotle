# Digital Aristotle

This is the code required for a potential implementation of a [Digital Aristotle](https://www.youtube.com/watch?v=7vsCAM17O-M&pp=ygURZGlnaXRhbCBhcmlzdG90bGU%3D).

Altough the idea in this video have always been on the back of my mind, I really only started to think that something could be doable after the rise of open-weights LLM. This project is starting as very modest, since it is only focused in providing quality education for the class of 4eme in french education system. That being said, the code really is what is driving the discussion, and one could adapt it for another program of the french school system - or even another school system.

## Understanding Digital Aristotle

### In theory

The concept of a Digital Aristotle is not new and the idea is very simple. Alexander the Great famously had as his private tutor the philosopher Aristotle. The idea is to use technology to provide a similar private tutor that has as much knowledge as Aristotle had and that knows the student, their progression, their strength and their weaknesses. With all this one could expect this tool to be of great use to students to help them learn more, faster and more efficiently.

The idea stands in sharp contrast from the typical school system, where one teacher knows about one subject and lectures ~30 students. Although the material presented may most likely be of great use to a portion of the students, many will not learn as much as they could. One can always argue that we need *more* teachers or that the teachers invest themselves *more* or even that the student invest themselves *more*. While I certainly agree with the critics on those points, I fear that these proposition are not always easily doable. The Digital Aristotle aims to provide a solution that is very cost efficient, since it requires only a website to be put up.

If you are interested in the conversation around this topic, here's a couple of YouTube videos that you may start with :

- [Digital Aristotle: Thoughts on the Future of Education](https://www.youtube.com/watch?v=7vsCAM17O-M)
- [Reflections on Digital Aristotle](https://www.youtube.com/watch?v=y0jxmlckTVM)

### Issues

In practice, a lot of what these videos discussed was the use of videos in traditional education. Due to personal experience with tradiational vulgarisation, I was always a bit skeptical on the efficiency of these. While the videos are great, they suffear, i think, from a couple problems :

1. **It is not clear how much the average student engages with the video.** This point I fear is most important, a key aspect of a Digital Aristotle is how it can adapt to a given student. A teacher can answer a specific question, can give specific exercises, etc, etc. The video on the other hand, is just the video. It cannot reexplain a given context that a student has not understood. It cannot set up a lab experience to carry a given point home. Furthermore, the public of this video often has a predisposition to enjoying these videos, since most of the time they have went looking for them in their spare time. It cannot be expected that this effect will be conserved at scale.

2. **It is not clear how much the average student understands and remembers the content of the video.** This point is in my opinion probably the big problem. If you are not convinced of this, pick a topic that you have watched many videos about. Maybe even pick a subject that you feel the video educator has done an excellent job explaining. Then try to do a test, if you have children, take their test, if you have friends who study this subject, take their test. You will most likely realise that you remember much less about the concepts, and some of the harder to grasp concept, you have an oversimplification and lack a practical application of the subject. Another way to realise this fact is that you have most likely not used these videos in your own study.

3. **A video lacks a human touch.** This point as been made by many, but it really must be emphasised. I've already alluted to it in my first point, but here I want to touch on all the things that lacks from a social point of view. The idea of replacing teachers with machine really robs the education of students from very personal moments where the student learns to learn in a *social* setting. They get to understand the boundaries between them and their friends, they get to understand the expertise of the teacher. They even get to understand that sometimes, the teacher is just another person, with their own flaws, but that they still have to follow their lead. All of this is a given, but a lot of the more optimistic prediction remove this social aspect from education and do not replace it.

4. **It attempts to do too much.** In general all these points drive me to the conclusion that these tools are really attempting too much. So instead of going for the education revolution, why not settle for an evolution. Of course, with time, it could become much more, but not for now. In fact, if we use this as our starting point, how we can use AI, data science and algorithms to personalise teaching, maybe we could get better result.

5. **Not focused around your program.** Finally, it's a general issue with a lot of these tools, but a lot of them are not directly connected with the program that the students are doing. This seems wasteful, the students learn about topics different than what they see in school, they forget about it, then they have to relearn it in school. The other way happens too, they learn about something in school, they forget it, then they have to relearn it on their own time. Along this inneficiency, there is also often a problem that a lot of the online course have a disconnect with the expectation of your teacher. A proper Digital Aristotle would understand these concerns and focus on improving the understanding of these subjects.

### In practice

As I've stated, I fear that maybe Digital Aristotle is a bit too much. The name is good, so I've kept it for this project, but the scope is much more reserved.

This platform mixes three key concept in an attempt to be as useful as possible to the students.

- **Productivity** Now this may be a pet pieve of mine, i agree. But I really think that a hollistic approach to help the student life, beyond just academics would be useful to the student. We dont want the students to micro-manage the efficiency of their time-blocked calendar, their project oriented todo-lists or start making spreadsheets of their time tracking.. But if we simplify and automate, we can probably hide 90% of the complexity and get 90% of the result AND a good reason for the student to use the platform.

- **Academic** By focusing directly on the school program itself, and providing AI assisted tools to engage with the student, along with providing useful techniques for memorisation and understanding, like flashcards, mindmaps, active recall, multi-modal explanation, we can do better. Maybe not the actual Digital Aristotle, but at least a tool that promises that every minute spent on top of school on the platform is higher efficiency than if the student were to study alone.

- **Gamification** We want to increase the time the students spend on the platform studying. We could use the (often predatory) strategies used in many game, the daily reward, the daily goals, social events, buying digital accessories with points, etc, to our advantage. It would need to be low-profile and not distracting, but could result in a good motivation for the student to come to the platform, even when they're not 100% convinced they want to study, only to be tricked into studying.

By focusing on these three core, I think this program would result in an improvement for students. Though it has no objective to replace the teachers, it could offer a very efficient platform that helps the student better understand what they have studied during the previous day, or week, and help them manage their school obligation in an easier way.

Below are a list of screenshots from the webview.

## Installation

If you want to run your own instance of `digital-aristotle`, the easiest way is to deploy it via docker. Please understand that, since it uses a LLM for many background tasks, a good CPU and good amount of RAM is required. If you are going to have 10 students using the platform, it is a good idea to have around 10 cores and 64gb.

Here is an example of a `docker-compose.yml` that you may use:

```docker-compose
---
version: "2.3"
services:

  digital-aristotle:
    image: paulchambaz/digital-aristotle:latest
    environment:
        - OLLAMA_ADDRESS="digital-aristotle-ollama"
    volumes:
      - /path/to/digital-aristotle/config:/config
      - /path/to/digital-aristotle/data:/data
    ports:
      - 3000:3000
      - 3001:3001 #optional
    depends_on: 
      -digital-aristotle-ollama
    networks:
      - digital-aristotle
    restart: unless-stopped

  digital-aristotle-ollama:
    image: ollama/ollama:latest
    volumes:
      - /path/to/digital-aristotle/ollama:/root/.ollama 
    deploy: # optional
      resources:
        reservations:
          devices:
          - driver: nvidia
            capabilities: [gpu]
    networks:
      - digital-aristotle
    restart: unless-stopped

  networks:
    digital-aristotle:
```

You can choose to open the port `3001`, it can be used to reset the website if so desired.

Once you have added your docker container, you will need to set up some kind of reverse proxy for it to work. Here is an example with nginx.

```nginx
server {
    listen 80;
    listen [::]:80;

    # make sure to update the following with your domain name
    server_name digital-aristotle.fr www.digital-aristotle.fr;

    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    listen [::]:443 ssl http2;

    # make sure to update the following with your domain name
    server_name digital-aristotle.fr www.digital-aristotle.fr;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
    }
}
```

Make sure to add SSL credentials in order to be able to use https, you can do so for free with certbot.


This is a general way of installing `digital-aristotle` on any linux machine with `docker` and `nginx`. If this does not fit your usecase, make sure to adapt these recommended settings.

## Build

### Nix

If you want to build, it is strongly recommended to install and use nix.

```sh
nix build
```

If you want to build the docker container yourself :

```sh
nix develop
just build-docker
```

### Without nix

Building the project without nix is a little harder, and I haven't tested it. I will attempt to provide instructions:

You will need to install the following programs and libraries :

- `rustup`
- `cargo-leptos`
- `dart-sass`
- `trunk`
- `tailwindcss`
- `binaryen`
- `scdoc`
- `pkg-config`
- `openssl_3`
- `just`
- `trunk`

```sh
rustup default nightly
rustup target add wasm32-unknown-unknown
just build
just test # for validation
```

If you want to build the docker, it should be simpler, you only need to install `docker` :

```sh
docker build --no-cache -t digital-aristotle:latest .
```

## Contribution

If you want to help with the project, do keep in mind that we will focus on providing french education first, and then move on to other regions. If you understand that, then feel free to read the contribution.md file in detail.
