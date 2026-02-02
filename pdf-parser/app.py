import os
import logging
from flask import Flask, request, jsonify
from pypdf import PdfReader
import io
import re
from datetime import datetime

app = Flask(__name__)

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)


class ReceiptParser:
    """Parser for extracting structured data from PDF receipts."""
    
    def __init__(self):
        self.patterns = {
            'rewe': {
                'store_name': r'REWE',
                'address': r'([A-Za-zäöüß\s]+\d+)',
                'postal_city': r'(\d{5})\s+([A-Za-zäöüß\s]+)',
                'date': r'(\d{2}\.\d{2}\.\d{4})',
                'time': r'(\d{2}:\d{2})',
                'total': r'SUMME\s+EUR\s+([\d,]+)',
                'payment': r'Geg\.\s+(\w+)\s+EUR',
                'bon_nr': r'Bon-Nr\.:\s*(\d+)',
                'market': r'Markt:\s*(\d+)',
                'register': r'Kasse:\s*(\d+)',
                'operator': r'Bed\.:\s*(\d+)',
                'bonus': r'Bonus-Guthaben:\s*([\d,]+)\s*EUR',
                'tax_line': r'([AB])=\s*([\d,]+)%\s+([\d,]+)\s+([\d,]+)\s+([\d,]+)'
            }
        }
    
    def extract_text_from_pdf(self, pdf_file):
        """Extract text from PDF file."""
        try:
            reader = PdfReader(pdf_file)
            text = ""
            for page in reader.pages:
                text += page.extract_text() + "\n"
            return text
        except Exception as e:
            logger.error(f"Error extracting text from PDF: {str(e)}")
            raise
    
    def parse_rewe_receipt(self, text):
        """Parse REWE receipt text into structured data."""
        lines = text.split('\n')
        
        data = {
            'store': 'REWE',
            'address': None,
            'city': None,
            'postal_code': None,
            'items': [],
            'total': 0.0,
            'date': None,
            'time': None,
            'receipt_number': None,
            'market_number': None,
            'register_number': None,
            'operator_number': None,
            'payment_method': None,
            'bonus_balance': None,
            'tax_details': {},
            'raw_text': text
        }
        
        # Extract store info, date, time, receipt details
        for line in lines:
            # Address
            if not data['address']:
                addr_match = re.search(self.patterns['rewe']['address'], line)
                if addr_match and 'REWE' not in line:
                    data['address'] = addr_match.group(1).strip()
            
            # Postal code and city
            postal_match = re.search(self.patterns['rewe']['postal_city'], line)
            if postal_match:
                data['postal_code'] = postal_match.group(1)
                data['city'] = postal_match.group(2).strip()
            
            # Date
            date_match = re.search(self.patterns['rewe']['date'], line)
            if date_match and not data['date']:
                data['date'] = date_match.group(1)
            
            # Time
            time_match = re.search(self.patterns['rewe']['time'], line)
            if time_match and not data['time'] and 'Bon-Nr' in line:
                data['time'] = time_match.group(1)
            
            # Total
            total_match = re.search(self.patterns['rewe']['total'], line)
            if total_match:
                data['total'] = float(total_match.group(1).replace(',', '.'))
            
            # Payment method
            payment_match = re.search(self.patterns['rewe']['payment'], line)
            if payment_match:
                data['payment_method'] = payment_match.group(1)
            
            # Receipt/Bon number
            bon_match = re.search(self.patterns['rewe']['bon_nr'], line)
            if bon_match:
                data['receipt_number'] = bon_match.group(1)
            
            # Market number
            market_match = re.search(self.patterns['rewe']['market'], line)
            if market_match:
                data['market_number'] = market_match.group(1)
            
            # Register
            register_match = re.search(self.patterns['rewe']['register'], line)
            if register_match:
                data['register_number'] = register_match.group(1)
            
            # Operator
            operator_match = re.search(self.patterns['rewe']['operator'], line)
            if operator_match:
                data['operator_number'] = operator_match.group(1)
            
            # Bonus balance
            bonus_match = re.search(self.patterns['rewe']['bonus'], line)
            if bonus_match:
                data['bonus_balance'] = float(bonus_match.group(1).replace(',', '.'))
            
            # Tax breakdown
            tax_match = re.search(self.patterns['rewe']['tax_line'], line)
            if tax_match:
                tax_category = tax_match.group(1)
                data['tax_details'][tax_category] = {
                    'rate': float(tax_match.group(2).replace(',', '.')),
                    'net': float(tax_match.group(3).replace(',', '.')),
                    'tax': float(tax_match.group(4).replace(',', '.')),
                    'gross': float(tax_match.group(5).replace(',', '.'))
                }
        
        # Extract line items
        in_items_section = False
        i = 0
        while i < len(lines):
            line = lines[i].strip()
            
            # Skip header and footer sections
            if 'EUR' in line and 'REWE' not in line and not in_items_section:
                in_items_section = True
                i += 1
                continue
            
            if 'SUMME' in line or '-------' in line:
                in_items_section = False
            
            if in_items_section and line:
                # Parse item line format: "PRODUCT NAME 2,49 B"
                # Check if line ends with price and tax category
                parts = line.split()
                
                if len(parts) >= 2:
                    # Check if last part is tax category (A, B, or A/B with *)
                    tax_cat = None
                    is_deposit = False
                    price_idx = -1
                    
                    if parts[-1] in ['A', 'B'] or parts[-1] in ['A*', 'B*']:
                        tax_cat = parts[-1].replace('*', '')
                        is_deposit = '*' in parts[-1]
                        price_idx = -2
                    elif len(parts) > 1 and re.match(r'^\d+,\d{2}$', parts[-1]):
                        price_idx = -1
                    
                    # Try to extract price
                    if price_idx and re.match(r'^\d+,\d{2}$', parts[price_idx]):
                        price = float(parts[price_idx].replace(',', '.'))
                        name_parts = parts[:price_idx]
                        
                        # Check if there's a discount marker
                        is_discount = 'rabatt' in line.lower() or line.startswith(' ')
                        
                        # Check next line for quantity info
                        quantity = 1.0
                        unit_price = price
                        
                        if i + 1 < len(lines):
                            next_line = lines[i + 1].strip()
                            # Check for "2 Stk x 1,39" format
                            qty_match = re.search(r'(\d+)\s+Stk\s+x\s+([\d,]+)', next_line)
                            if qty_match:
                                quantity = float(qty_match.group(1))
                                unit_price = float(qty_match.group(2).replace(',', '.'))
                                i += 1  # Skip next line as we've processed it
                        
                        if name_parts and len(' '.join(name_parts)) > 1:
                            data['items'].append({
                                'name': ' '.join(name_parts),
                                'price': price,
                                'quantity': quantity,
                                'unit_price': unit_price,
                                'tax_category': tax_cat,
                                'is_discount': is_discount,
                                'is_deposit': is_deposit
                            })
            
            i += 1
        
        return data
    
    def parse_pdf(self, pdf_file):
        """Main method to parse PDF receipt."""
        text = self.extract_text_from_pdf(pdf_file)
        
        # Detect receipt type (currently only REWE)
        if 'REWE' in text.upper():
            return self.parse_rewe_receipt(text)
        
        # Default generic parsing
        return {
            'store': 'Unknown',
            'items': [],
            'total': 0.0,
            'raw_text': text,
            'date': None,
            'time': None
        }


parser = ReceiptParser()


@app.route('/health', methods=['GET'])
def health():
    """Health check endpoint."""
    return jsonify({'status': 'healthy', 'service': 'pdf-parser'}), 200


@app.route('/parse', methods=['POST'])
def parse_pdf():
    """
    Parse a PDF receipt and return structured data.
    
    Expected: multipart/form-data with 'file' field containing PDF
    Returns: JSON with extracted receipt data
    """
    try:
        if 'file' not in request.files:
            return jsonify({'error': 'No file provided'}), 400
        
        file = request.files['file']
        
        if file.filename == '':
            return jsonify({'error': 'Empty filename'}), 400
        
        if not file.filename.lower().endswith('.pdf'):
            return jsonify({'error': 'File must be a PDF'}), 400
        
        # Parse the PDF
        pdf_bytes = io.BytesIO(file.read())
        result = parser.parse_pdf(pdf_bytes)
        
        logger.info(f"Successfully parsed PDF: {file.filename}")
        
        return jsonify({
            'success': True,
            'data': result,
            'filename': file.filename
        }), 200
        
    except Exception as e:
        logger.error(f"Error parsing PDF: {str(e)}")
        return jsonify({
            'success': False,
            'error': str(e)
        }), 500


if __name__ == '__main__':
    port = int(os.getenv('PORT', 5000))
    app.run(host='0.0.0.0', port=port, debug=True)
