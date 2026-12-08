This is the backend, if you wish the frontend see:

https://github.com/Ha0ru1W3n/gyarb_1frontend

The purpose of the study is to test the coding ability of AI models GPT-4.1 and GPT-5.6 luna.
The two models represent one of the best last temperature determinism controlled models and a relatively recent more complicated reasoning model with an entirely different approach to determinism.

For a model difference crash course, the temperature is simply a parameter you enter along with the rest of the request when calling openAI API, which is then used as a factor when treating the probability scores for the next token, hence altering determinism. 2 is most undeterministic with most variations and 0 is the opposite extreme.

The reasoning model like 5.6 on the other hand is one that recursively takes more factors into consideration and makes a second system scrutinize itself and by such manually altering scores for next possible token. This is supposedly the better performing model across the board compared to GPT-4

For this test we have formulated two tasks, one rate limiter, and one mathematical base converter program. Both have golden standards, or rather requirements, to fulfill, specified in the prompts each model wrote for itself. The requirements and the golden standards were both handpicked by me, with some fill in from Gemini 4 hydrogen

The golden standards are stored in the /testdata dir with the main prompt for each model in each performance setting in presets.go, where the test harness code also resides, and the system prompt instruction about the rules of this study that must be conformed to such as 1 attempt only, is in research.go.

The rest is really CRUD action, you got routes, and among them, you have functions that starts studies, summarizes studies, analyzes studies, measures parameters, as well as integration logic with calling openAI API. The GPT_KEY.txt is a placeholder for where I put the openAI key, could not be bothered to put it safely in environment variables for non production purposes.

Start reading at /cmd, then go to /api and start reading handler.go, from where you go to any part that you might find interesting.

Parts of this was to an extent written by AI such as the test harness code, as well as initial openAI integration code to kick things off, but most are written and optimized by me. Over 500 lines of unneeded parameters and impossible edge checks as well as advanced regex logic for readability I cleaned up round 2. So if you import the code now the output format might not exactly match the files under /data

The rest is just go and read, entire thing with logic and reasoning behind decisions is extensively commented to my own understanding only, my control and organization over the entire project absolute. 

And with that, happy reading!



