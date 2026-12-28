# Understanding how Microsoft's markitdown package converts a YouTube video link to markdown

This example uses RunView.py to track code execution in Microsoft's [markitdown package](https://github.com/microsoft/markitdown)
while it converts a [YouTube link](https://www.youtube.com/watch?v=dQw4w9WgXcQ) to a markdown file.

To begin, download and extract the source code from the above repo link (this example used version 0.1.10).
Add this short [script](assets/03_microsoft_markitdown_with_youtube_video/run_markdown.py) to the project root directory.
Then, run the script inside RunView.py, replacing the path placeholder with your own path:

```$ runview --output-file markitdown.html --project-root /path/to/markitdown python3 run_markdown.py```

Open the [generated HTML file](assets/03_microsoft_markitdown_with_youtube_video/markitdown.html) and navigate to our script file
```run_markdown.py``` in the project's root directory. We will examine the conversion process in line 5.
Click on the YouTube URL, which will select the call to ```md.convert()```, then select the first (and only) event occurrence in the event table at the bottom.

<img src="assets/03_microsoft_markitdown_with_youtube_video/convert_call.png" width="75%" />

To see what code this function call activates, click on the "show downstream events" button on the right side of the events menu above the table.
This will open a separate tab, with all the downstream events highlighted in green.
Navigate to ```src/markitdown/converters/```. Strangely, it looks like many of the different converters were accessed, even though we do not expect them to be used for a YouTube link:

<img src="assets/03_microsoft_markitdown_with_youtube_video/converters_1.png" width="60%" />

Let's navigate into ```_docx_converter``` in the right-side downstream event browser. Observe the the only highlighted events are in lines 58 through 65 and seem to perform a compatibility check between the input and the .docx format.

<img src="assets/03_microsoft_markitdown_with_youtube_video/docx_converter_1.png" width="60%" />

Close the right panel using the "X" button and navigate to ```src/markitdown/converters/_docx_converter.py```.
Select ```stream_info``` in line 58, select the event occurrence in the table, and click on the "previous" button.

<img src="assets/03_microsoft_markitdown_with_youtube_video/docx_converter_2.png" width="60%" />

This will take you to ```src/markitdown/_markitdown.py```, where the ```accepts``` method is called. The events table has 13 values returned from this function call: 12 False and 1 True.
This tells us that the markitdown engine calls this function for each converter type, until it finds one that accepts the input type. That is why many unrelated converters were activated by the call to ```md.convert``` in our main script. 

<img src="assets/03_microsoft_markitdown_with_youtube_video/accepts.png" width="55%" />

Click on the ```converter.convert``` in line 736, just a few lines below, and select the one occurrence. Click on "Show downstream events".
This time you will observe that only ```_youtube_converter.py``` is activated after accepting the input type.

<img src="assets/03_microsoft_markitdown_with_youtube_video/converters_2.png" width="18%" />

We will now dig deeper into the YouTube converter. Close the downstream event browser and navigate to ```src/markitdown/converters/_youtube_converter.py```.
Scroll down to ```convert``` in line 89, where the conversion work is done using the [BeautifulSoup](https://launchpad.net/beautifulsoup) package.
Click on the reference to ```meta``` in line 110. You'll see 95 references to ```Tag``` objects in the table, but no recorded values.
This is because RunView.py, by default, records only values for primitive types or builtin collections of primitive types.

<img src="assets/03_microsoft_markitdown_with_youtube_video/tag_empty.png" width="30%" />

Let's rerun RunView.py while recording values for ```Tag``` objects. We will also allow longer recorder strings than the default.

```$ runview --data-types Tag --str-max-chars 250 --output-file markitdown_with_tag.html --project-root /path/to/markitdown python3 run_markdown.py```

Open the [generated HTML file](assets/03_microsoft_markdown_with_youtube_video/markitdown_with_tag.html) and navigate to the same event.
You will now see the table populated with strings describing the different tags extracted from the provided URL.

<img src="assets/03_microsoft_markitdown_with_youtube_video/tag.png" width="65%" />

Click on ```metadata``` and ```content``` in line 115. In the events table, you can see how a dictionary gets populated with string representations of the tags.

<img src="assets/03_microsoft_markitdown_with_youtube_video/content.png" width="40%" />

Later on, markitdown only uses a subset of the metadata to generate the markdown test. Click on the different calls to ```self._get``` starting at line 138 to see what values are being used.

<img src="assets/03_microsoft_markitdown_with_youtube_video/runtime.png" width="40%" />

You can see the entire output by clicking on ```webpage_text``` in line 213 (hint: increase --str-max-chars as needed).