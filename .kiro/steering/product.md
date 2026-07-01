# Product

This is a web tool to assist a Shopee Affiliate. It consumes Shopee's OpenAPI (GraphQL) to:
- List products with discounts
- Generate links to the product to be copied to WhatsApp, using the Affiliate's link

## User Stories

### 1. As an affiliate I want to list products with discounts

The products must be listed paginating 50 products per page, ordered by:
1. ITEM_SOLD_DESC = 2 (available through API)
2. Rating (not available through API, must be done on the backend)
3. PRICE_ASC = 4 (available through API)

The following fields must be listed for each product:
- Name
- Image
- Original price
- Discounted price
- Discount percentage
- Rating (with stars)
- Commission rate
- When offer started
- When offer ends

The design must be clean and user friendly. Products must be displayed in a grid layout, similar to the Shopee website.

### 2. As an affiliate I want to go to the product page to see more details

When the user clicks on a product, they should be taken to the product page where they can see more details about the product, including the product description, reviews, and other information.

### 3. As an affiliate I want to generate a link to the product page to share with my customers

Given a product listed on the product search results (User Story #1), when the user clicks on "Generate Link", it should generate a link to the product page so that the affiliate can share it with their customers.

Operation to be used: `generateShortLink`.

### 4. As an affiliate I want to generate a message to share with my customers on my WhatsApp group

Given a product listed on the product search results (User Story #1), when the user clicks on "Generate Message", it should generate a message to share with customers on a WhatsApp group.
The message should follow the format: 

```
{Headline - To be defined by the Affiliate}
{Product Name}

De: R$ {Original Price}
Por: R$ {Discount Price} 🔥🔥

🛒 Compre aqui:
{Short Link URL}

⚠️ Promoção sujeita a alteração a qualquer momento
```

The short link URL must be generated using the `generateShortLink` operation, similar to US #3.
