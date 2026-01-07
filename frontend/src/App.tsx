import { useState } from "react"
import styles from "../src/app.module.css"
import { ConvertPptxToPdf } from "../wailsjs/go/main/App"

function App() {

  const [file, setFile] = useState<File>()


  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files.length > 0) {
      setFile(e.target.files[0])
    }
  }

  const handleSubmit = async () => {
    if (!file) { return }
    const buffer = await file.arrayBuffer()//basically malloc(filesize) => pass file binary into that memory
    const arrayStructure = new Uint8Array(buffer)// I think this is essentially a Uint8Array that points to the buffers memory adress
    const regularArray: number[] = []
    for (let i = 0; i < arrayStructure.length; i++) {
      regularArray.push(arrayStructure[i])
    }
    ConvertPptxToPdf(regularArray)
  }

  return (
    <div id="App">

      <div className={styles.container}>
        <p>Enter pptx file here</p>
        <input type="file" onChange={handleChange} />
        <button onClick={handleSubmit}>submit</button>
      </div>

    </div>)
}

export default App
