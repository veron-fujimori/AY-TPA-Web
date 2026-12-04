from flask import Flask, request, jsonify
import tensorflow as tf
import numpy as np
import cv2
import dlib

app = Flask(__name__)

MODEL_PATH = 'FAYce_Recognition.keras'
model = None
INPUT_SHAPE_HW = (128, 128)

try:
    model = tf.keras.models.load_model(MODEL_PATH)
    if model and hasattr(model, 'input_shape') and isinstance(model.input_shape, tuple) and len(model.input_shape) == 4:
        detected_shape = tuple(model.input_shape[1:3])
        if detected_shape[0] is not None and detected_shape[1] is not None:
            INPUT_SHAPE_HW = detected_shape
    print(f"Model '{MODEL_PATH}' dimuat. Input (H,W): {INPUT_SHAPE_HW}")
except Exception as e:
    print(f"Error saat memuat model H5 '{MODEL_PATH}': {e}. Menggunakan default input shape {INPUT_SHAPE_HW}")

face_cascade = cv2.CascadeClassifier(cv2.data.haarcascades + 'haarcascade_frontalface_default.xml')
detector_dlib = dlib.get_frontal_face_detector()
predictor_path = "shape_predictor_68_face_landmarks.dat"
try:
    predictor = dlib.shape_predictor(predictor_path)
    has_predictor = True
    print("Model facial landmark berhasil dimuat")
except:
    has_predictor = False
    print("Model facial landmark tidak tersedia, melanjutkan tanpa landmark detection")

def enhance_image(img):
    gray = cv2.cvtColor(img, cv2.COLOR_RGB2GRAY)
    clahe = cv2.createCLAHE(clipLimit=2.0, tileGridSize=(8, 8))
    gray_enhanced = clahe.apply(gray)
    blurred = cv2.GaussianBlur(gray_enhanced, (5, 5), 0)
    return gray, blurred

def detect_faces_multi_method(img, min_confidence=0.6):
    gray, enhanced = enhance_image(img)
    faces = []
    
    opencv_faces = face_cascade.detectMultiScale(
        enhanced,
        scaleFactor=1.1,
        minNeighbors=5,
        minSize=(30, 30)
    )
    
    dlib_faces = detector_dlib(enhanced, 1)
    
    for (x, y, w, h) in opencv_faces:
        faces.append((x, y, x+w, y+h, 0.8))
    
    for face in dlib_faces:
        x, y = face.left(), face.top()
        w, h = face.right() - x, face.bottom() - y
        faces.append((x, y, x+w, y+h, 0.9))
    
    if len(faces) > 0:
        boxes = np.array([[x, y, x2, y2] for (x, y, x2, y2, _) in faces])
        scores = np.array([score for (_, _, _, _, score) in faces])
        indices = cv2.dnn.NMSBoxes(boxes, scores, min_confidence, 0.4)
        
        if len(indices) > 0:
            filtered_faces = []
            for i in indices.flatten():
                filtered_faces.append(faces[i])
            faces = filtered_faces
    
    if has_predictor and len(faces) > 0:
        verified_faces = []
        for (x, y, x2, y2, conf) in faces:
            rect = dlib.rectangle(int(x), int(y), int(x2), int(y2))
            shape = predictor(gray, rect)
            
            if shape.num_parts > 0:
                verified_faces.append((x, y, x2, y2, min(conf + 0.1, 1.0)))
        
        if verified_faces:
            faces = verified_faces
    
    if faces:
        faces.sort(key=lambda x: x[4], reverse=True)
        return faces[0]
    
    return None

def crop_and_align_face(img, face_coords):
    if face_coords is None:
        return img, False
        
    x, y, x2, y2, _ = face_coords
    
    padding_percent = 0.25
    height, width = img.shape[:2]
    
    pad_w = int((x2 - x) * padding_percent)
    pad_h = int((y2 - y) * padding_percent)
    
    x1_pad = max(0, x - pad_w)
    y1_pad = max(0, y - pad_h)
    x2_pad = min(width, x2 + pad_w)
    y2_pad = min(height, y2 + pad_h)
    
    face_img = img[y1_pad:y2_pad, x1_pad:x2_pad]
    
    if face_img.size == 0:
        return img, False
        
    return face_img, True

def preprocess_image(image_bytes, target_hw_shape):
    try:
        nparr = np.frombuffer(image_bytes, np.uint8)
        img = cv2.imdecode(nparr, cv2.IMREAD_COLOR)
        if img is None: 
            return None, False, "Gagal membaca gambar"
        
        img_rgb = cv2.cvtColor(img, cv2.COLOR_BGR2RGB)
        
        max_dimension = 1000
        height, width = img_rgb.shape[:2]
        if max(height, width) > max_dimension:
            scale = max_dimension / max(height, width)
            img_rgb = cv2.resize(img_rgb, (int(width * scale), int(height * scale)))
        
        face_coords = detect_faces_multi_method(img_rgb)
        
        if face_coords is None:
            img_contrast = cv2.convertScaleAbs(img_rgb, alpha=1.5, beta=0)
            face_coords = detect_faces_multi_method(img_contrast)
            
            if face_coords is None:
                print("Tidak ada wajah terdeteksi, menggunakan gambar lengkap")
                img_resized = cv2.resize(img_rgb, target_hw_shape)
                img_normalized = img_resized.astype(np.float32) / 255.0
                img_batch = np.expand_dims(img_normalized, axis=0)
                return img_batch, False, "Tidak ada wajah terdeteksi"
            else:
                img_rgb = img_contrast
        
        face_img, success = crop_and_align_face(img_rgb, face_coords)
        if not success:
            img_resized = cv2.resize(img_rgb, target_hw_shape)
            img_normalized = img_resized.astype(np.float32) / 255.0
            img_batch = np.expand_dims(img_normalized, axis=0)
            return img_batch, False, "Gagal crop wajah"
        
        img_resized = cv2.resize(face_img, target_hw_shape)
        img_normalized = img_resized.astype(np.float32) / 255.0
        img_batch = np.expand_dims(img_normalized, axis=0)
        
        return img_batch, True, "Berhasil memproses wajah"
    except Exception as e:
        print(f"Error preprocess: {e}")
        return None, False, f"Error: {str(e)}"

@app.route('/verify', methods=['POST'])
def verify_face_endpoint():
    if model is None:
        return jsonify({"error": "Model tidak dimuat"}), 500

    if 'image_file' not in request.files:
        return jsonify({"error": "File 'image_file' tidak ditemukan"}), 400

    file = request.files['image_file']
    if file.filename == '':
        return jsonify({"error": "Tidak ada file dipilih"}), 400

    try:
        image_bytes = file.read()
        processed_image, face_detected, message = preprocess_image(
            image_bytes, 
            target_hw_shape=(INPUT_SHAPE_HW[1], INPUT_SHAPE_HW[0])
        )

        if processed_image is None:
            return jsonify({"error": "Gagal memproses gambar"}), 400
            
        prediction = model.predict(processed_image)
        is_human_probability = float(prediction[0])
        
        threshold = 0.6
        is_human = is_human_probability > threshold

        return jsonify({
            "is_human": bool(is_human),
            "confidence": is_human_probability,
            "face_detected": face_detected,
            "message": message
        })
    except Exception as e:
        print(f"Error prediksi: {e}")
        return jsonify({"error": f"Kesalahan internal: {str(e)}"}), 500

@app.route('/', methods=['GET'])
def health_check():
    """Health check endpoint untuk Docker"""
    return jsonify({
        "status": "healthy",
        "message": "Flask Face Verification Service is running",
        "model_loaded": model is not None
    }), 200

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5000)