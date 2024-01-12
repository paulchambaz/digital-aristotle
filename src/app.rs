use leptos::*;
use leptos_meta::*;
use leptos_router::*;
use ollama_rs::{*, generation::completion::request::GenerationRequest};

#[component]
pub fn App() -> impl IntoView {
    // Provides context that manages stylesheets, titles, meta tags, etc.
    provide_meta_context();

    view! {
        // injects a stylesheet into the document <head>
        // id=leptos means cargo-leptos will hot-reload this stylesheet
        <Stylesheet id="leptos" href="/pkg/leptos_start.css"/>

        // sets the document title
        <Title text="Welcome to Leptos"/>

        // content for this welcome page
        <Router>
            <main>
                <Routes>
                    <Route path="" view=HomePage/>
                    <Route path="/*any" view=NotFound/>
                </Routes>
            </main>
        </Router>
    }
}

/// Renders the home page of your application.
#[component]
fn HomePage() -> impl IntoView {
    // Creates a reactive value to update the button
    let (count, set_count) = create_signal(0);
    let on_click = move |_| set_count.update(|count| *count += 1);

    let (prompt, set_prompt) = create_signal(String::new());
    let (answer, set_answer) = create_signal(String::new());

    let on_answer = {
        let prompt = prompt.clone();
        let set_answer = set_answer.clone();
        move |_| {
            let prompt = prompt.get().clone();
            println!("test: {}", prompt);
            spawn_local(async move {
                let answer = ollama_test(prompt).await;
                set_answer(answer);
            });
        }
    };

    view! {
        <h1>"Digital Aristotle"</h1>
        <button on:click=on_click>"Click Me: " {count}</button>

        <input type="text" bind:value=prompt />
        <button on:click=on_answer>"Submit"</button>
        <div>
            <h2>"Local Models"</h2>
            <p>{answer}</p>
        </div>
    }
}

async fn ollama_test(prompt: String) -> String {
    let ollama = Ollama::default();
    let model = "mistral:latest".to_string();
    println!("starting generation with prompt : [ {} ]", prompt);
    let res = ollama.generate(GenerationRequest::new(model, prompt)).await.unwrap();
    println!("finished generating response : [ {} ]", res.response);
    res.response
}

/// 404 - Not Found
#[component]
fn NotFound() -> impl IntoView {
    // set an HTTP status code 404
    // this is feature gated because it can only be done during
    // initial server-side rendering
    // if you navigate to the 404 page subsequently, the status
    // code will not be set because there is not a new HTTP request
    // to the server
    #[cfg(feature = "ssr")]
    {
        // this can be done inline because it's synchronous
        // if it were async, we'd use a server function
        let resp = expect_context::<leptos_actix::ResponseOptions>();
        resp.set_status(actix_web::http::StatusCode::NOT_FOUND);
    }

    view! {
        <h1>"Not Found"</h1>
    }
}
